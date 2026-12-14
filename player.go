package main

import (
	"context"
	"fmt"
	rl "github.com/gen2brain/raylib-go/raylib"
	"math/rand/v2"
	"sort"
	"strings"
	"time"
)

type player struct {
	previous, distance                                                             int
	previousAngle, journey, towardDeck, speed, console, dragY, liftByHand, startDB float32
	shownGain                                                                      bands
	hover                                                                          map[int]float32
	focus, tuning                                                                  bool
	eq                                                                             equalizer
	chrome, elapsed, lift, row                                                     float32
	activity                                                                       time.Time
	tracks                                                                         []*track
	seen                                                                           map[string]int
	at                                                                             int
	song                                                                           *source
	playing, shuffle, showLyrics, list, exit, muted                                bool
	mode                                                                           int
	vol                                                                            float32
	history                                                                        []int
	lines                                                                          []lyric
	peaks                                                                          envelope
	cancel                                                                         context.CancelFunc
	results                                                                        chan envelope
	arts                                                                           chan artResult
	jobs                                                                           chan *track
	files                                                                          chan []string
	offset, rotation, reveal, pan, tilt, lyricsMode, drawer                        float32
	hue                                                                            [3]float32
	frame, scroll                                                                  int
	message                                                                        string
	until                                                                          time.Time
	drag                                                                           string
	dragX                                                                          float32
	dragIndex                                                                      int
	lastWheel                                                                      time.Time
	mouse                                                                          bool
	hovered                                                                        int
	lastCleanup                                                                    int
}

func newPlayer() *player {
	a := &player{previous: -1, hover: map[int]float32{}, chrome: 1, lift: 1, seen: map[string]int{}, vol: .68, at: -1, hovered: -1, results: make(chan envelope, 1), jobs: make(chan *track, 12), arts: make(chan artResult, 3), files: make(chan []string, 8), hue: [3]float32{.39, .22, .45}}
	go artQueue(a.jobs, a.arts)
	volume(a.vol)
	return a
}
func (a *player) current() *track {
	if a.at < 0 || a.at >= len(a.tracks) {
		return nil
	}
	return a.tracks[a.at]
}
func (a *player) notice(s string) { a.message = s; a.until = time.Now().Add(2200 * time.Millisecond) }
func (a *player) append(paths []string, focus bool) {
	first := -1
	total := len(a.tracks)
	for _, p := range paths {
		k := strings.ToLower(p)
		id, ok := a.seen[k]
		if !ok {
			id = len(a.tracks)
			a.seen[k] = id
			a.tracks = append(a.tracks, basic(p))
		}
		if first < 0 {
			first = id
		}
	}
	if first < 0 {
		if focus {
			a.notice("未找到 FLAC、MP3、WAV 或 OGG 音乐")
		}
		return
	}
	if a.at < 0 || focus {
		a.selectTrack(first, 0, a.playing)
	}
	if focus && len(a.tracks) > total {
		a.notice(fmt.Sprintf("已添加 %d 首音乐", len(a.tracks)-total))
	}
}
func (a *player) add(paths []string) {
	if len(paths) == 0 {
		return
	}
	go func() {
		ch := make(chan []string, 2)
		go func() { gather(paths, ch); close(ch) }()
		first := true
		for batch := range ch {
			if first {
				a.files <- append([]string{""}, batch...)
				first = false
			} else if len(batch) > 0 {
				a.files <- batch
			}
		}
	}()
}
func (a *player) selectTrack(idx, step int, resume bool) {
	if idx < 0 || idx >= len(a.tracks) {
		return
	}
	if a.cancel != nil {
		a.cancel()
	}
	if a.playing {
		a.song.pause()
	}
	a.song.close()
	a.playing = false
	a.previous, a.previousAngle = a.at, a.rotation
	if a.previous == idx {
		a.previous = -1
	}
	if a.previous >= 0 {
		step = idx - a.previous
		if step > len(a.tracks)/2 {
			step -= len(a.tracks)
		} else if -step > len(a.tracks)/2 {
			step += len(a.tracks)
		}
	} else {
		step = 0
	}
	if absInt(step) > 5 {
		a.previous = -1
		step = 0
	}
	a.distance = step
	a.at = idx
	t := a.current()
	a.song = openAudio(t.path)
	a.lines = lyrics(t.path)
	a.peaks = envelope{}
	a.reveal = 0
	a.rotation = 0
	a.row = 0
	a.offset = 0
	if a.song == nil {
		a.notice("无法读取这首歌，试试其他曲目")
		return
	}
	ctx, cancel := context.WithCancel(context.Background())
	a.cancel = cancel
	go analyze(ctx, t.path, a.results)
	if resume {
		a.toggle()
	}
}
func (a *player) toggle() {
	if a.song == nil {
		if a.at < 0 {
			a.add(pick())
		} else {
			a.selectTrack(a.at, 0, true)
		}
		return
	}
	if a.playing {
		a.song.pause()
		a.playing = false
		return
	}
	if a.song.time() >= a.song.length {
		a.song.seek(0)
	}
	a.applyEQ()
	a.playing = a.song.play()
	if !a.playing {
		a.notice("请检查系统音频输出设备")
	}
}
func wrap(n, count int) int { return (n%count + count) % count }
func (a *player) step(dir int, auto bool) {
	n := len(a.tracks)
	if n == 0 {
		return
	}
	idx := wrap(a.at+dir, n)
	if a.shuffle && n > 1 {
		if dir < 0 && len(a.history) > 0 {
			idx = a.history[len(a.history)-1]
			a.history = a.history[:len(a.history)-1]
		} else {
			a.history = append(a.history, a.at)
			if len(a.history) > 128 {
				a.history = a.history[1:]
			}
			idx = wrap(a.at+1+rand.IntN(n-1), n)
		}
	}
	if auto && a.mode == 2 {
		idx = a.at
	}
	a.selectTrack(idx, dir, a.playing || auto)
}
func (a *player) seek(v float64) {
	if a.song != nil && !a.song.seek(v) {
		a.notice("无法跳转到这个位置")
	}
}
func (a *player) setVol(v float32) { a.vol = clamp(v, 0, 1); a.muted = false; volume(a.vol) }
func (a *player) mute() {
	if a.vol == 0 {
		a.setVol(.55)
		return
	}
	a.muted = !a.muted
	if a.muted {
		volume(0)
	} else {
		volume(a.vol)
	}
}
func (a *player) position() (float64, float64) {
	if a.song == nil {
		return 0, 0
	}
	return a.song.time(), a.song.length
}
func (a *player) line() int {
	pos, _ := a.position()
	return max(0, sort.Search(len(a.lines), func(i int) bool { return a.lines[i].sec > pos })-1)
}
func (a *player) request(i int) {
	t := a.tracks[i]
	t.last = a.frame
	if t.loading || t.tex.ID > 0 {
		return
	}
	select {
	case a.jobs <- t:
		t.loading = true
	default:
	}
}
func (a *player) update(dt float32) {

	select {
	case batch := <-a.files:
		focus := len(batch) > 0 && batch[0] == ""
		if focus {
			batch = batch[1:]
		}
		a.append(batch, focus)
	default:
	}
	select {
	case e := <-a.results:
		if t := a.current(); t != nil && t.path == e.path {
			a.peaks = e
		}
	default:
	}
	select {
	case r := <-a.arts:
		t := r.t
		if r.title != "" {
			t.title = r.title
		}
		if r.artist != "" {
			t.artist = r.artist
		}
		if r.pixels != nil {
			t.tex = upload(r.pixels)
			t.loading = false
		}
		t.tint = r.tint
	default:
	}
	if a.frame-a.lastCleanup >= 60 {
		a.lastCleanup = a.frame
		for _, t := range a.tracks {
			if t.tex.ID > 0 && a.frame-t.last > 150 {
				rl.UnloadTexture(t.tex)
				t.tex = rl.Texture2D{}
			}
		}
	}
	if a.playing {
		if a.song.time() >= a.song.length {
			if a.mode == 1 && !a.shuffle && a.at == len(a.tracks)-1 {
				a.toggle()
				a.seek(0)
			} else {
				a.step(1, true)
			}
		}
	}
	a.speed = towards(a.speed, flag(a.playing), dt*5)
	a.rotation += a.speed * dt * 1.23
	if a.rotation > 6.283185 {
		a.rotation -= 6.283185
	}
	a.elapsed += dt * a.speed
	if t := a.current(); t != nil {
		a.request(a.at)
		// 全屏期间保留左右两张封面，退出时可立刻绘制唱片架。
		if a.focus || a.showLyrics {
			for _, off := range []int{-1, 1, -2, 2, -3, 3, -4, 4, -5, 5} {
				a.request(wrap(a.at+off, len(a.tracks)))
			}
		}
		for i := range 3 {
			a.hue[i] = towards(a.hue[i], t.tint[i], dt*5)
		}
	}
	if a.drag != "deck" {
		a.offset = towards(a.offset, 0, dt*10)
	}
	a.reveal = min(1, a.reveal+dt/1.50)
	if a.reveal == 1 {
		a.previous = -1
		a.distance = 0
	}
	a.journey = clamp(a.journey+(2*flag(a.focus)-1)*dt/1.36, 0, 1)
	a.towardDeck = ease(.02, .96, a.journey)
	a.console = clamp(a.console+(2*flag(a.tuning)-1)*dt*4.1, 0, 1)
	for j, g := range a.eq.gains {
		a.shownGain[j] = towards(a.shownGain[j], g, dt*14)
	}
	for j, u := range a.hover {
		if j != a.hovered || a.focus {
			u = towards(u, 0, dt*12)
			if u == 0 {
				delete(a.hover, j)
			} else {
				a.hover[j] = u
			}
		}
	}
	if a.hovered >= 0 && !a.focus {
		a.hover[a.hovered] = towards(a.hover[a.hovered], 1, dt*12)
	}
	if a.drag != "deck" {
		a.liftByHand = towards(a.liftByHand, 0, dt*12)
	}
	a.lyricsMode = towards(a.lyricsMode, flag(a.showLyrics), dt*11)
	a.drawer = towards(a.drawer, flag(a.list), dt*14)
	park := !a.playing || a.journey < .79 || a.reveal < .77
	a.lift = towards(a.lift, flag(park), dt*8)
	if a.focus || a.showLyrics {
		row := float32(a.line())
		if abs(a.row-row) > 2 {
			a.row = row
		} else {
			a.row = towards(a.row, row, dt*10)
		}
	}
	fade := a.focus && a.playing && a.drag == "" && !a.list && !a.tuning && time.Since(a.activity) > 3*time.Second
	if fade {
		a.chrome = max(0, a.chrome-dt*2)
	} else {
		a.chrome = min(1, a.chrome+dt*5)
	}
	if !a.focus {
		a.chrome = 1
	}
}
func (a *player) close() {
	if a.cancel != nil {
		a.cancel()
	}
	exitAudio()
	a.song.close()
	for _, t := range a.tracks {
		if t.tex.ID != 0 {
			rl.UnloadTexture(t.tex)
		}
	}
	close(a.jobs)
}
