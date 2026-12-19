package main

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"

	rl "github.com/gen2brain/raylib-go/raylib"
)

type lyricReply struct {
	choices      []songMatch
	index        int
	lines        []lyric
	raw, message string
}
type lyricPicker struct {
	track     *track
	file      os.FileInfo
	query     songQuery
	alternate bool
	cancel    context.CancelFunc
	done      chan lyricReply
	result    lyricReply
	scroll    int
}

const instrumental = "这版标记为纯音乐"
const noSyncedLyrics = "这版没有同步歌词"

func cloudLyric(data []byte) lyricReply {
	var song struct {
		Code        int
		Nolyric     bool
		Lrc, Tlyric struct{ Lyric string }
	}
	if json.Unmarshal(data, &song) != nil || song.Code != 0 && song.Code != 200 {
		return lyricReply{message: "网易云歌词服务返回异常"}
	}
	if song.Nolyric {
		return lyricReply{message: instrumental}
	}
	raw := strings.TrimSpace(song.Lrc.Lyric)
	if translated := strings.TrimSpace(song.Tlyric.Lyric); raw != "" && translated != "" {
		raw += "\n" + translated
	}
	return syncedLyric(raw)
}
func syncedLyric(raw string) lyricReply {
	lines := parseLyrics([]byte(raw))
	if len(lines) == 0 {
		return lyricReply{message: noSyncedLyrics}
	}
	if len(lines) == 1 && (strings.Contains(lines[0].text, "纯音乐") || strings.EqualFold(lines[0].text, "[instrumental]")) {
		return lyricReply{message: instrumental}
	}
	return lyricReply{lines: lines, raw: raw}
}
func lyricVersion(ctx context.Context, picks []songMatch, index int) lyricReply {
	song := picks[index]
	var r lyricReply
	if song.synced != "" {
		r = syncedLyric(song.synced)
	} else {
		link := fmt.Sprintf("https://music.163.com/api/song/lyric?id=%d&lv=1&kv=1&tv=-1", song.id)
		b, busy := fetchArtwork(ctx, link, true)
		switch {
		case ctx.Err() != nil:
			r.message = lookupTimeout
		case busy:
			r.message = "网易云暂时限流，请稍后重试"
		case len(b) == 0:
			r.message = "连接网易云歌词服务失败"
		default:
			r = cloudLyric(b)
		}
	}
	r.choices, r.index = picks, index
	return r
}
func lookupLyrics(ctx context.Context, q artRequest) lyricReply {
	songs, msg := searchCloud(ctx, q)
	if msg != "" {
		return lyricReply{message: msg}
	}
	picks := cloudLyrics(songs)
	if len(picks) == 0 {
		return lyricReply{message: "网易云未匹配到歌曲，可以修改歌名或清空艺人再试"}
	}
	var r lyricReply
	for j := 0; j < min(len(picks), 8); j++ {
		r = lyricVersion(ctx, picks, j)
		if r.message != noSyncedLyrics && r.message != instrumental {
			break
		}
	}
	return r
}

func lookupLRCLib(ctx context.Context, q artRequest) lyricReply {
	query := url.Values{"track_name": {q.title}}
	if knownArtist(q.artist) {
		query.Set("artist_name", artistSeparator.Split(q.artist, 2)[0])
	}
	b, busy := fetchArtwork(ctx, "https://lrclib.net/api/search?"+query.Encode(), true)
	if ctx.Err() != nil {
		return lyricReply{message: lookupTimeout}
	}
	if busy {
		return lyricReply{message: "LRCLIB 暂时限流，请稍后重试"}
	}
	if len(b) == 0 {
		return lyricReply{message: "连接 LRCLIB 失败，请稍后重试"}
	}
	return lrclibResult(b, q)
}
func lrclibResult(data []byte, q artRequest) lyricReply {
	var songs []struct {
		ID                                             int
		TrackName, ArtistName, AlbumName, SyncedLyrics string
		Duration                                       float64
		Instrumental                                   bool
	}
	if json.Unmarshal(data, &songs) != nil {
		return lyricReply{message: "LRCLIB 返回异常"}
	}
	msg := "LRCLIB 未匹配到歌曲，可以修改歌名或清空艺人再试"
	var picks []songMatch
	for _, s := range songs {
		if !musicEqual(q.title, s.TrackName) || !artistListMatch(q.artist, s.ArtistName) {
			continue
		}
		if s.Instrumental {
			msg = instrumental
			continue
		}
		raw := strings.TrimSpace(s.SyncedLyrics)
		if !timestamp.MatchString(raw) {
			msg = noSyncedLyrics
			continue
		}
		c := songMatch{id: s.ID, title: cleaned(s.TrackName), artist: cleaned(s.ArtistName), album: cleaned(s.AlbumName), seconds: int(s.Duration), synced: raw}
		c.rank(q)
		picks = append(picks, c)
	}
	if len(picks) == 0 {
		return lyricReply{message: msg}
	}
	rankSongs(picks)
	r := syncedLyric(picks[0].synced)
	r.choices = picks
	return r
}

func (a *player) openLyricsPicker() {
	t := a.current()
	if t == nil || a.findLyrics != nil {
		return
	}
	info, err := os.Stat(t.path)
	if err != nil {
		a.notice("找不到当前歌曲文件")
		return
	}
	_, duration := a.position()
	a.findLyrics = &lyricPicker{track: t, file: info, query: newSongQuery(t, int(duration))}
	a.cancelDrag()
}
func (a *player) closeLyricsPicker() {
	if p := a.findLyrics; p != nil {
		if p.cancel != nil {
			p.cancel()
		}
		a.findLyrics = nil
	}
}

func (p *lyricPicker) search(next bool) {
	picks := p.result.choices
	if p.done != nil || next && len(picks) == 0 {
		return
	}
	q := p.query.value()
	if !next && q.title == "" {
		p.result.message = "请填写歌名"
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	ch := make(chan lyricReply, 1)
	p.cancel, p.done = cancel, ch
	p.query.focus = 0
	index, alternate := p.result.index, p.alternate
	go func() {
		defer cancel()
		switch {
		case next:
			ch <- lyricVersion(ctx, picks, (index+1)%len(picks))
		case alternate:
			ch <- lookupLRCLib(ctx, q)
		default:
			ch <- lookupLyrics(ctx, q)
		}
	}()
}
func (a *player) pollLyricsPicker() bool {
	p := a.findLyrics
	if p == nil {
		return false
	}
	if p.track != a.current() || a.mini || a.tray || a.focus {
		a.closeLyricsPicker()
		return true
	}
	select {
	case reply := <-p.done:
		p.done = nil
		p.result = reply
		p.scroll = 0
		return true
	default:
		return false
	}
}

func writeLyrics(path, data string) error {
	if strings.TrimSpace(data) == "" {
		return fmt.Errorf("歌词为空")
	}
	tmp, err := os.CreateTemp(filepath.Dir(path), ".lyrics-*")
	if err != nil {
		return err
	}
	tmpName := tmp.Name()
	defer os.Remove(tmpName)
	if _, err = tmp.WriteString(data + "\r\n"); err != nil {
		tmp.Close()
		return err
	}
	if err = tmp.Close(); err != nil {
		return err
	}
	return moveNew(tmpName, path)
}

func (a *player) applyLyrics(save bool) {
	p := a.findLyrics
	if p == nil || p.done != nil || p.track != a.current() || len(p.result.lines) == 0 {
		return
	}
	if save {
		info, err := os.Stat(p.track.path)
		if err != nil || p.file == nil || !os.SameFile(info, p.file) || info.Size() != p.file.Size() || !info.ModTime().Equal(p.file.ModTime()) {
			p.result.message = "歌曲文件已变化，请重新打开查找"
			return
		}
		path := strings.TrimSuffix(p.track.path, filepath.Ext(p.track.path)) + ".lrc"
		if err := writeLyrics(path, p.result.raw); err != nil {
			p.result.message = "未能保存，请检查目录权限，或选择仅本次使用"
			if os.IsExist(err) {
				p.result.message = "已保留同名歌词，可以选择仅本次使用"
			}
			return
		}
	}
	a.lines = p.result.lines
	a.row = float32(a.line())
	a.closeLyricsPicker()
	if save {
		a.notice("已载入歌词并保存到歌曲旁边")
	} else {
		a.notice("已载入歌词，切歌后恢复本地歌词")
	}
}

func (d *display) lyricsPanel(a *player, i *input) {
	p := a.findLyrics
	k, x, y := d.k, d.w/2, d.h/2
	box(0, 0, d.w, d.h, 0, alpha(rl.Black, .62))
	box(x-280*k, y-176*k, 560*k, 352*k, 20*k, dark)
	rim(x-280*k, y-176*k, 560*k, 352*k, 20*k, alpha(accent, .28))
	if i.button("close", "", x+247*k, y-143*k, k, sub) || i.pressed && !i.over(x, y, 560*k, 352*k) {
		a.closeLyricsPicker()
		return
	}
	text := func(s string, dx, dy, size, width float32, c C4) {
		d.text(s, x+dx*k, y+dy*k, size*k, 0, width*k, 500, 0, c)
	}
	button := func(s string, dx, dy, w float32, primary bool) bool {
		bx, by := x+dx*k, y+dy*k
		hot := i.hit(bx, by, w*k, 38*k)
		fill, fg := alpha(white, .07+.08*flag(hot)), white
		if primary {
			fill, fg = accent, dark
			if hot {
				fill = white
			}
		}
		box(bx-w*k/2, by-18*k, w*k, 36*k, 18*k, fill)
		d.label(s, bx, by, 14*k, fg)
		return hot && i.pressed
	}
	text("查找歌词", -248, -142, 20, 220, white)
	source := "网易云音乐"
	if p.alternate {
		source = "LRCLIB"
	}
	r := p.result
	if p.done != nil {
		text(p.query.summary(), -248, -100, 15, 496, accent)
		d.label("正在查询"+source+"…", x, y-12*k, 18*k, white)
		d.label("关闭面板可取消查找", x, y+24*k, 14*k, sub)
		return
	}
	if len(r.choices) == 0 {
		if button("网易云音乐", -185, -91, 126, !p.alternate) {
			p.alternate = false
			p.result = lyricReply{}
		}
		if button("LRCLIB", -62, -91, 100, p.alternate) {
			p.alternate = true
			p.result = lyricReply{}
		}
		text("按歌名和艺人查询，不发音频", 30, -91, 14, 218, sub)
		d.queryFields(&p.query, i, x-248*k, y-37*k, 496*k)
		text("点击可修改，清空艺人可只搜歌名", -248, 54, 14, 495, sub)
		text(r.message, -248, 86, 14, 496, accent)
		text("保存会新建同名 LRC，保留已有文件", -248, 134, 14, 340, sub)
		if button("联网查找", 182, 134, 134, true) {
			p.search(false)
		}
		return
	}
	c := r.choices[r.index]
	text(fmt.Sprintf("%s    %d / %d", source, r.index+1, len(r.choices)), 13, -142, 14, 200, accent)
	text(c.title, -248, -102, 18, 391, white)
	if c.seconds > 0 {
		text(clock(float64(c.seconds)), 175, -102, 15, 72, accent)
	}
	by := c.artist
	if c.album != "" {
		by += "    ·    " + c.album
	}
	text(by, -248, -73, 14, 495, sub)
	if len(r.lines) > 0 {
		box(x-248*k, y-48*k, 496*k, 112*k, 10*k, alpha(white, .045))
		if i.over(x, y+8*k, 496*k, 112*k) {
			p.scroll = max(0, min(p.scroll-int(i.wheel), len(r.lines)-4))
		}
		for j, l := range r.lines[p.scroll:min(p.scroll+4, len(r.lines))] {
			dy := float32(j)*25 - 30
			text(clock(l.sec), -232, dy, 13, 60, sub)
			word := l.text
			if l.translation != "" {
				word += "    ·    " + cleaned(l.translation)
			}
			text(word, -165, dy, 15, 400, white)
		}
		hint := fmt.Sprintf("共 %d 行，滚轮预览", len(r.lines))
		if c.seconds > 0 && p.query.request.seconds > 0 && absInt(c.seconds-p.query.request.seconds) > 3 {
			hint += "，时长不同，请核对版本"
		}
		if r.message != "" {
			hint = r.message
		}
		text(hint, -248, 86, 14, 496, accent)
		if button("仅本次使用", 58, 134, 118, false) {
			a.applyLyrics(false)
			return
		}
		if button("使用并保存", 189, 134, 118, true) {
			a.applyLyrics(true)
			return
		}
	} else {
		text(r.message, -248, 2, 16, 496, accent)
		text("可以换个版本，或返回搜索切换来源", -248, 37, 14, 496, sub)
	}
	if button("重新搜索", -197, 134, 102, false) {
		p.result = lyricReply{}
		return
	}
	if len(r.choices) > 1 && button("换一版", -86, 134, 98, false) {
		p.search(true)
	}
}
