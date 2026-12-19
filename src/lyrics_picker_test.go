package main

import (
	"context"
	rl "github.com/gen2brain/raylib-go/raylib"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func cloudChoices(b []byte, q artRequest) []artChoice {
	songs, _ := matchCloud(b, q)
	return cloudCovers(songs)
}
func cloudLyricsChoices(b []byte, q artRequest) []songMatch {
	songs, _ := matchCloud(b, q)
	return cloudLyrics(songs)
}

func TestSongVariants(t *testing.T) {
	b := []byte(`{"result":{"songs":[
 {"id":1,"name":"Title","tns":["译名"],"ar":[{"name":"Band","alia":["乐队"]},{"name":"Guest"}],"al":{"picUrl":"https://p1.music.126.net/1.jpg"}},
 {"id":2,"name":"Title","tns":["译名"],"ar":[{"name":"Bandit"}],"al":{"picUrl":"https://p1.music.126.net/2.jpg"}},
 {"id":3,"name":"Title","tns":["译名"],"ar":[{"name":"Band"}]}
 ]}}`)
	for _, q := range []artRequest{{artist: "乐队", title: "Title（译名）"}, {artist: "Band, Guest", title: "Title (译名)"}, {artist: "B.and", title: "译名"}} {
		cover := cloudChoices(b, q)
		l := cloudLyricsChoices(b, q)
		if len(cover) != 1 || len(l) == 0 || l[0].id != 1 {
			t.Errorf("%+v cover=%v lyrics=%v", q, cover, l)
		}
	}
	if got := cloudChoices(b, artRequest{artist: "Band", title: "Title"}); len(got) != 1 {
		t.Errorf("artist substring matched: %v", got)
	}
	if got := cloudChoices(b, artRequest{artist: "Band", title: "Title (Live)"}); len(got) != 0 {
		t.Errorf("live mixed with studio: %v", got)
	}
	if got := cloudLyricsChoices(b, artRequest{artist: "Band", title: "Title"}); len(got) != 2 || got[1].id != 3 {
		t.Errorf("missing image affected lyrics: %v", got)
	}
}

func TestLyricRawAndSave(t *testing.T) {
	b := []byte(`{"lrc":{"lyric":"[00:01.00]原文"},"tlyric":{"lyric":"[00:01.00]译文"}}`)
	reply := cloudLyric(b)
	path := filepath.Join(t.TempDir(), "song.lrc")
	if err := writeLyrics(path, reply.raw); err != nil {
		t.Fatal(err)
	}
	if err := writeLyrics(path, "[00:01]replacement"); !os.IsExist(err) {
		t.Error("existing lyric not protected", err)
	}
	lines := lyrics(path)
	if len(lines) != 1 || lines[0].text != "原文" || lines[0].translation != "译文" {
		t.Fatal("bilingual lyrics changed", lines)
	}
}
func TestLyricsSources(t *testing.T) {
	for _, tc := range []struct{ data, want string }{
		{`{"nolyric":true}`, instrumental},
		{`{"lrc":{"lyric":"[00:00]纯音乐，请欣赏"}}`, instrumental},
		{`{"lrc":{"lyric":"text only"}}`, noSyncedLyrics},
		{`{"code":503}`, "网易云歌词服务返回异常"},
	} {
		if r := cloudLyric([]byte(tc.data)); r.message != tc.want || len(r.lines) != 0 {
			t.Error(tc, r.message)
		}
	}
	payload := []byte(`[
 {"id":1,"trackName":"Song","artistName":"Band","duration":230,"syncedLyrics":"[00:03]first"},
 {"id":2,"trackName":"Song","artistName":"Band","duration":210,"syncedLyrics":"[00:00]second"},
 {"id":3,"trackName":"Song (Live)","artistName":"Band","duration":210,"syncedLyrics":"[00:03]live"},
 {"id":4,"trackName":"Song","artistName":"Bandit","duration":210,"syncedLyrics":"[00:03]wrong"},
 {"id":5,"trackName":"Song","artistName":"Band","duration":210,"syncedLyrics":null}
 ]`)
	q := artRequest{artist: "Band", title: "Song", seconds: 210}
	r := lrclibResult(payload, q)
	if len(r.choices) != 2 || len(r.lines) != 1 || r.lines[0].text != "second" {
		t.Fatal("match and duration", r)
	}
	next := lyricVersion(context.Background(), r.choices, 1)
	if next.index != 1 || next.lines[0].text != "first" {
		t.Fatal("switch")
	}
}
func TestLyricsLifecycle(t *testing.T) {
	path := filepath.Join(t.TempDir(), "原唱 - 歌名.wav")
	if err := os.WriteFile(path, []byte("sample"), 0600); err != nil {
		t.Fatal(err)
	}
	a := player{tracks: []*track{basic(path), {}}}
	a.openLyricsPicker()
	p := a.findLyrics
	if p == nil || p.done != nil {
		t.Fatal("triggered network")
	}
	p.search(true)
	if p.done != nil {
		t.Fatal("empty next")
	}
	q := a.activeQuery()
	q.key(rl.KeyTab, false)
	q.typeText("新歌名")
	q.key(rl.KeyTab, false)
	q.key(rl.KeyBackspace, false)
	if q.value().title != "新歌名" || q.value().artist != "" || a.current().title != "歌名" || a.current().artist != "原唱" {
		t.Fatal("query edits")
	}
	p.result = syncedLyric("[00:00]first\n[00:01]second")
	if err := os.WriteFile(path, []byte("different"), 0600); err != nil {
		t.Fatal(err)
	}
	a.applyLyrics(true)
	if len(lyrics(path)) > 0 || len(a.lines) > 0 || !strings.Contains(p.result.message, "变化") {
		t.Fatal("stale file written")
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	p.cancel = cancel
	p.done = make(chan lyricReply, 1)
	p.done <- p.result
	a.at = 1
	a.pollLyricsPicker()
	if ctx.Err() == nil || a.findLyrics != nil || len(a.lines) != 0 {
		t.Fatal("stale result")
	}
}
