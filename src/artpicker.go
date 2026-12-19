package main

import (
	"context"
	"fmt"
	rl "github.com/gen2brain/raylib-go/raylib"
	"os"
	"time"
)

type artPicker struct {
	track  *track
	query  songQuery
	file   string
	saved  bool
	cancel context.CancelFunc
	done   chan artReply
	result artReply
	tex    rl.Texture2D
}

func (p *artPicker) clearPreview() {
	if p.tex.ID != 0 {
		rl.UnloadTexture(p.tex)
		p.tex = rl.Texture2D{}
	}
}
func (a *player) closeArtPicker() {
	if p := a.findArt; p != nil {
		if p.cancel != nil {
			p.cancel()
		}
		p.clearPreview()
		a.findArt = nil
	}
}
func (a *player) openArtPicker() {
	t := a.current()
	if t == nil {
		return
	}
	info, err := os.Stat(t.path)
	if err != nil || coverDir == "" {
		a.notice("无法定位音乐或程序目录")
		return
	}
	_, dur := a.position()
	name := coverFile(t.path, info)
	_, err = os.Lstat(name)
	a.findArt = &artPicker{track: t, query: newSongQuery(t, int(dur)), file: name, saved: err == nil}
	a.cancelDrag()
}
func (p *artPicker) search(next bool) {
	if p.done != nil || next && len(p.result.choices) == 0 {
		return
	}
	query := p.query.value()
	if query.title == "" {
		p.result.message = "请填写歌名"
		return
	}
	p.query.focus = 0
	p.clearPreview()
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	p.cancel = cancel
	ch := make(chan artReply, 1)
	p.done = ch

	picks := p.result.choices
	index := p.result.index
	go func() {
		defer cancel()
		if !next {
			ch <- lookupFront(ctx, query)
			return
		}
		ch <- getFront(ctx, picks, (index+1)%len(picks))
	}()
}
func (a *player) pollArtPicker() bool {
	p := a.findArt
	if p == nil {
		return false
	}
	if p.track != a.current() || a.mini || a.tray || a.focus {
		a.closeArtPicker()
		return true
	}
	if a.sleeping {
		return false
	}
	select {
	case reply := <-p.done:
		p.done = nil
		p.result = reply
		if reply.preview != nil {
			p.tex = upload(reply.preview)
			p.result.preview = nil
		}
		return true
	default:
		return false
	}
}
func (a *player) changeArtwork(undo bool) {
	p := a.findArt
	if p == nil || p.track != a.current() || p.track.loading || p.done != nil {
		return
	}
	t := p.track
	info, err := os.Stat(t.path)
	if err != nil || coverFile(t.path, info) != p.file {
		a.closeArtPicker()
		a.notice("歌曲已变化，请重新打开封面")
		return
	}
	if undo {
		if !p.saved {
			return
		}
		err = os.Remove(p.file)
	} else {
		if p.tex.ID == 0 || len(p.result.data) == 0 {
			return
		}
		err = storeFront(p.file, p.result.data)
	}
	if err != nil {
		p.result.message = "请检查 Prism.covers 目录写入权限"
		return
	}
	if t.tex.ID != 0 {
		rl.UnloadTexture(t.tex)
		t.tex = rl.Texture2D{}
	}
	t.noCover = false
	a.artRevision++
	a.request(a.at)
	a.closeArtPicker()
	if undo {
		a.notice("已恢复本地封面")
	} else {
		a.notice("已保存到 Prism.covers")
	}
}
func (d *display) coverActions(a *player, i *input, y float32) {
	k := d.k
	x := d.w - 300*k
	hot := i.hit(x, y, 80*k, 38*k)
	col := accent
	if hot {
		col = white
		i.tip = "识别电脑正在播放的音乐  R"
		i.tx = x
		i.ty = y + 42*k
	}

	box(x-40*k, y-17*k, 80*k, 34*k, 17*k, col)
	for j, h := range []float32{5, 11, 17, 9, 5} {
		box(x+(float32(j)*3.5-25)*k, y-h*k/2, 2*k, h*k, k, dark)
	}
	d.label("识曲", x+11*k, y, 14*k, dark)
	if hot && i.pressed {
		i.pressed = false
		i.tip = ""
		a.askSystem()
	}
	x = 241 * k
	hot = i.hit(x, y, 82*k, 38*k)
	box(x-41*k, y-16*k, 82*k, 32*k, 16*k, alpha(white, .055+.09*flag(hot)))
	rim(x-41*k, y-16*k, 82*k, 32*k, 16*k, alpha(white, .13))
	label := "封面"
	if t := a.current(); t != nil && t.noCover {
		label = "找封面"
	}
	d.label(label, x, y, 14*k, accent)
	if hot && i.pressed {
		i.pressed = false
		if a.current() == nil {
			a.notice("请先选择歌曲")
		} else {
			a.openArtPicker()
		}
	}
}
func (d *display) coverPanel(a *player, i *input) {
	p := a.findArt
	k := d.k
	x, y := d.w/2, d.h/2
	box(0, 0, d.w, d.h, 0, alpha(rl.Black, .62))
	box(x-280*k, y-176*k, 560*k, 352*k, 20*k, dark)
	rim(x-280*k, y-176*k, 560*k, 352*k, 20*k, alpha(accent, .28))
	if i.button("close", "", x+247*k, y-143*k, k, sub) || i.pressed && !i.over(x, y, 560*k, 352*k) {
		a.closeArtPicker()
		return
	}
	text := func(s string, dx, dy, size, width float32, col C4) {
		d.text(s, x+dx*k, y+dy*k, size*k, 0, width*k, 500, 0, col)
	}
	button := func(s string, dx, w float32, primary bool) bool {
		bx, by := x+dx*k, y+134*k
		hot := i.hit(bx, by, w*k, 38*k)
		fill, fg := alpha(white, .07+.08*flag(hot)), white
		if primary {
			fill = accent
			fg = dark
			if hot {
				fill = white
			}
		}
		box(bx-w*k/2, by-18*k, w*k, 36*k, 18*k, fill)
		d.label(s, bx, by, 14*k, fg)
		return hot && i.pressed
	}
	text("歌曲封面", -248, -142, 20, 220, white)
	text(p.query.summary(), -248, -106, 15, 490, accent)
	preview := p.tex
	if preview.ID == 0 && len(p.result.choices) == 0 {
		preview = p.track.tex
	}
	if preview.ID != 0 {
		draw(preview, x-248*k, y-78*k, 162*k, 162*k, white)
	} else {
		box(x-248*k, y-78*k, 162*k, 162*k, 8*k, alpha(white, .05))
		icon("disc", x-167*k, y+3*k, 3*k, sub)
	}
	if p.done != nil {
		text("正在查找封面…", -58, -37, 17, 295, white)
		text("关闭面板可取消查找", -58, 2, 14, 295, sub)
		return
	}
	picks := p.result.choices
	if len(picks) == 0 {
		d.queryFields(&p.query, i, x-58*k, y-58*k, 304*k)
		text("先查网易云，再查 MusicBrainz 和封面库", -58, 30, 14, 310, sub)
		if button("联网查找", 182, 134, true) {
			p.search(false)
		}
	} else {
		c := picks[p.result.index]
		source := "网易云音乐"
		if groupID.MatchString(c.id) {
			source = "MusicBrainz"
		}
		text(fmt.Sprintf("%s    候选 %d / %d", source, p.result.index+1, len(picks)), -58, -62, 14, 285, accent)
		text(c.album, -58, -29, 18, 303, white)
		text(c.artist, -58, -1, 15, 303, sub)
		hint := "请核对歌手和专辑版本"
		if source == "MusicBrainz" && !musicArtistMatch(p.query.request.artist, c.artist) {
			hint = "艺人未匹配，请仔细核对"
		} else if p.query.request.album != "" && !musicEqual(p.query.request.album, c.album) {
			hint = "专辑与本地标签不同"
		} else if c.seconds > 1 && p.query.request.seconds > 0 && absInt(c.seconds-p.query.request.seconds) > 3 {
			hint = "时长不同，可能是其他版本"
		}
		if c.seconds > 1 {
			hint += "    " + clock(float64(c.seconds))
		}
		text(hint, -58, 31, 14, 305, accent)
		if button("修改搜索", -62, 90, false) {
			p.clearPreview()
			p.result = artReply{}
			return
		}
		if len(picks) > 1 && button("换一张", 42, 98, false) {
			p.search(true)
			return
		}
		if p.tex.ID == 0 && button("重试", 182, 134, true) {
			p.search(false)
			return
		}
		if p.tex.ID != 0 && button("使用这张", 182, 134, true) {
			a.changeArtwork(false)
			return
		}
	}
	text(p.result.message, -58, 64, 14, 308, accent)
	if p.saved && p.done == nil && button("恢复本地封面", -181, 134, false) {
		a.changeArtwork(true)
	}
}
