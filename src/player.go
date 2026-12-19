package main

import (
	"context"
	"fmt"
	rl "github.com/gen2brain/raylib-go/raylib"
	"math"

	"slices"
	"sort"
	"strings"
	"time"
)

type player struct {
	listening                  *listening
	findArt                    *artPicker
	findLyrics                 *lyricPicker
	identify                   *identification
	pending                    chan recognitionReply
	nextSong                   *source
	nextIndex                  int
	attempted                  bool
	planMode                   int
	planShuffle, planNormalize bool
	planCount                  int
	extras

	language, delay                                                                int
	desktop                                                                        bool
	volumeUntil                                                                    time.Time
	metering                                                                       bool
	output                                                                         endpoint
	exclusive, normalize                                                           bool
	meters                                                                         [2]float32
	held                                                                           []jewel
	sleeping                                                                       bool
	stopArt                                                                        chan struct{}
	asleepAt                                                                       float64
	artRevision                                                                    int
	playHover, playPress                                                           float32
	playHot                                                                        bool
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
	measuring                                                                      bool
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
	lastWheel, lastNotch, cueUntil                                                 time.Time
	mouse                                                                          bool
	hovered                                                                        int
	lastCleanup                                                                    int
}

func newPlayer() *player {
	a := &player{previous: -1, hover: map[int]float32{}, chrome: 1, lift: 1, seen: map[string]int{}, vol: .68, at: -1, hovered: -1, results: make(chan envelope, 1), files: make(chan []string, 8), hue: [3]float32{.39, .22, .45}}
	a.wideView = true
	a.reverseChannels(false)
	a.resetMonitors()
	a.favorites = map[string]bool{}
	a.startArtwork()
	volume(a.vol * a.sleepGain())
	return a
}

func (a *player) startArtwork() {
	a.jobs = make(chan *track, 12)
	a.arts = make(chan artResult, 3)
	a.catalog = make(chan artResult, 16)
	a.stopArt = make(chan struct{})
	go artQueue(a.jobs, a.arts, a.stopArt)
}

func (a *player) stopArtwork() {
	if a.stopArt == nil {
		return
	}
	close(a.stopArt)
	close(a.jobs)
	// 唤醒后使用新队列，旧解码任务即使晚到也不会占用新队列。
	a.stopArt, a.jobs, a.arts, a.catalog = nil, nil, nil, nil
	if a.indexing {
		a.indexing = false
		a.tagCursor = a.tagStart
	}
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
			t := basic(p)
			t.favorite = a.favorites[k]
			a.tracks = append(a.tracks, t)
			a.dirty = true
		}
		if first < 0 {
			first = id
		}
	}
	if a.resumePath != "" && !focus {
		if n, ok := a.seen[strings.ToLower(a.resumePath)]; ok {
			a.resumePath = ""
			a.selectTrack(n, 0, false)
			a.seek(a.resumeSec)
			return
		}
	}
	if focus {
		a.resumePath = ""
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
	if len(paths) == 1 && isPlaylist(paths[0]) {
		go func() { a.files <- append([]string{"@playlist"}, readPlaylist(paths[0])...) }()
		return
	}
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
	a.syncSong(true)
	if a.playing {
		if resume && a.song.time() < a.song.length {
			fadeSong()
		}
		a.song.pause()
	}
	a.song.close()
	a.playing = false
	if len(a.queue) > 0 && !slices.Contains(a.queue, idx) {
		a.order(nil)
	}
	a.adopt(idx, step, openAudio(a.tracks[idx].path))
	if resume && a.song != nil {
		a.toggle()
	}
}
func (a *player) adopt(idx, step int, s *source) {
	if idx < 0 || idx >= len(a.tracks) {
		return
	}
	a.stopAnalysis()
	a.closeLyricsPicker()
	a.attempted = false
	a.flipped = false
	a.flip = 0
	a.drift = 0
	a.previous, a.previousAngle = a.at, a.rotation
	if a.previous == idx {
		a.previous = -1
	}
	if a.previous >= 0 {
		if wrap(a.previous+step, len(a.tracks)) != idx || absInt(step) != 1 {
			step = idx - a.previous
		}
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
	a.song = s
	a.lines = nil
	a.asleepAt = 0
	a.peaks = envelope{}
	a.reveal = 0
	a.rotation = 0
	a.row = 0
	a.offset, a.returnSpeed = 0, 0
	a.held = nil
	if a.song == nil {
		a.notice("无法读取这首歌，试试其他曲目")
		return
	}
	if !a.sleeping || a.normalize {
		a.prepareView()
	}
}
func (a *player) toggle() {
	a.syncSong(true)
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
	balance(a.balance)
	a.applyLevel()
	a.cueUntil = time.Time{}
	a.playing = a.song.route(a.output, a.exclusive)
	if !a.playing && a.exclusive {
		a.exclusive = false
		a.playing = a.song.route(a.output, false)
		a.notice("独占不可用或采样率不匹配，已切回共享")
	}
	if !a.playing {
		a.notice("请检查系统音频输出设备")
	} else if a.deviceHz == 0 {
		a.deviceHz = mixRate(a.output)
	}
}
func wrap(n, count int) int { return (n%count + count) % count }
func (a *player) step(dir int, auto bool) {
	idx, ok := a.neighbor(dir, auto)
	if !ok {
		if auto && a.playing {
			a.toggle()
			a.seek(0)
		}
		return
	}
	if a.shuffle && len(a.tracks) > 1 {
		if dir < 0 && len(a.history) > 0 {
			a.history = a.history[:len(a.history)-1]
		} else {
			a.history = append(a.history, a.at)
			if len(a.history) > 128 {
				a.history = a.history[1:]
			}
		}
	}
	if auto {
		a.selectTrack(idx, dir, true)
	} else {
		a.manualTrack(idx, dir, a.playing)
	}
}
func (a *player) seek(v float64) {
	a.syncSong(true)
	if a.song != nil && !a.song.seek(v) {
		a.notice("无法跳转到这个位置")
	}
}
func (a *player) setVol(v float32) {
	a.vol = clamp(v, 0, 1)
	a.muted = false
	volume(a.vol * a.sleepGain())
	a.volumeUntil = time.Now().Add(time.Second)
}
func (a *player) audibleVolume() float32 {
	if a.muted {
		return 0
	}
	return a.vol
}
func (a *player) nudgeVolume(steps float32) {
	if a.muted && steps <= 0 {
		a.volumeUntil = time.Now().Add(time.Second)
		return
	}
	a.setVol(a.audibleVolume() + steps/100)
}
func (a *player) mute() {
	if a.vol == 0 {
		a.setVol(.55)
		return
	}
	a.muted = !a.muted
	if a.muted {
		volume(0)
	} else {
		volume(a.vol * a.sleepGain())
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
	return max(0, sort.Search(len(a.lines), func(i int) bool { return a.lineTime(i) > pos+.0001 })-1)
}
func (a *player) lineTime(i int) float64 { return a.lines[i].sec + float64(a.delay)/1000 }
func (a *player) request(i int) {
	t := a.tracks[i]
	t.last = a.frame
	if t.loading || t.noCover || t.tex.ID > 0 {
		return
	}
	select {
	case a.jobs <- t:
		t.loading = true
	default:
	}
}
func (a *player) update(dt float32) {
	if !a.cueUntil.IsZero() && time.Now().After(a.cueUntil) {
		a.stopChime()
	}
	a.syncSong(a.planMode != a.mode || a.planShuffle != a.shuffle || a.planNormalize != a.normalize || a.planCount != len(a.tracks))
	if changed := deviceChanged(); changed != 0 || a.playing && outputLost() {
		pause := changed == 0 || a.output.id == "" && changed&1 != 0
		if a.output.id != "" && changed != 0 {
			pause = true
			for _, out := range outputs() {
				if out.id == a.output.id {
					pause = false
					break
				}
			}
		}
		if pause {
			if a.playing {
				a.toggle()
			}
			exitAudio()
			a.deviceHz = 0
			a.notice("输出设备已变化，请确认后继续播放")
		}
	}
	a.timerTick(time.Now())
	a.indexTags()

	select {
	case batch := <-a.files:
		playlist := len(batch) > 0 && batch[0] == "@playlist"
		focus := playlist || len(batch) > 0 && batch[0] == ""
		if focus {
			batch = batch[1:]
		}
		if focus {
			a.order(nil)
		}
		a.append(batch, focus)
		if playlist && len(batch) > 0 {
			ids := make([]int, 0, len(batch))
			seen := map[int]bool{}
			for _, p := range batch {
				idx := a.seen[strings.ToLower(p)]
				if !seen[idx] {
					ids = append(ids, idx)
					seen[idx] = true
				}
			}
			a.order(ids)
			a.notice(fmt.Sprintf("已载入播放列表，共 %d 首", len(ids)))
		}
	default:
	}
	select {
	case e := <-a.results:
		if t := a.current(); t != nil && t.path == e.path {
			a.peaks = e
			if e.measured {
				a.measuring = false
				t.measured, t.loudness = true, e.loudness
				a.applyLevel()
			}
		}
	default:
	}
	if a.playing {
		a.preload()
		if a.song.time() >= a.song.length {
			if a.syncSong(true) {
				return
			}
			a.step(1, true)
		}
	}
	if on := (a.tuning || a.focus && a.playing) && !a.sleeping; on != a.metering {
		setMeter(on)
		a.metering = on
	}
	if a.sleeping {
		return
	}
	select {
	case r := <-a.arts:
		t := r.t
		a.assignTags(r)
		t.loading = false
		t.noCover = r.pixels == nil
		if r.pixels != nil {
			t.tex = upload(r.pixels)
		}
		t.tint = r.tint
		a.artRevision++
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
	if a.tuning || a.focus {
		var levels [2]float32
		if a.metering {
			levels = meterLevels()
		}
		for j, v := range levels {
			target := clamp((20*float32(math.Log10(float64(max(v, .001))))+40)/40, 0, 1)
			a.meters[j] = towards(a.meters[j], target, dt*mix(5, 24, flag(target > a.meters[j])))
		}
	}
	a.playHover = towards(a.playHover, flag(a.playHot), dt*16)
	a.playPress = towards(a.playPress, 0, dt*13)
	a.speed = towards(a.speed, flag(a.playing), dt*mix(3.6, 5.3, flag(a.playing)))
	a.rotation += a.speed * dt * (2 * 3.14159265 * 100 / 180)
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
		if a.offset != 0 {
			a.rewindSlide(dt)
		}
	}
	if a.offset == 0 && a.drag != "deck" {
		a.held = nil
		a.reveal = min(1, a.reveal+dt*(1/1.36+a.drift))
	}
	if a.reveal == 1 {
		a.previous = -1
		a.distance = 0
	}
	a.drift = towards(a.drift, 0, 1-float32(math.Exp(-5*float64(dt))))
	if a.showLyrics || a.focus {
		a.flipped = false
	}
	a.flip = clamp(a.flip+(2*flag(a.flipped)-1)*dt*1.65, 0, 1)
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
	park := !a.playing || (!a.mini && a.journey < .765) || a.reveal < .77
	a.armSpeed += ((flag(park)-a.lift)*196 - 25*a.armSpeed) * min(dt, .04)
	a.lift = clamp(a.lift+a.armSpeed*min(dt, .04), 0, 1)
	if abs(a.lift-flag(park)) < .0005 {
		a.lift = flag(park)
		a.armSpeed = 0
	}
	if a.focus || a.showLyrics {
		row := float32(a.line())
		if abs(a.row-row) > 2 {
			a.row = row
		} else {
			a.row = towards(a.row, row, 1-float32(math.Exp(-float64(dt)*10)))
		}
	}
	fade := a.focus && a.playing && a.drag == "" && !a.list && !a.tuning && !a.options && a.identify == nil && a.chooser == nil && !a.updates.visible && time.Since(a.activity) > 3*time.Second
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
	a.dismissRecognition()
	if a.listening != nil {
		result := <-a.listening.finished
		clear(result.wav)
		a.listening = nil
	}
	a.closeArtPicker()
	a.closeLyricsPicker()
	a.syncSong(true)
	a.stopAnalysis()
	setMeter(false)
	exitAudio()
	a.song.close()
	for _, t := range a.tracks {
		if t.tex.ID != 0 {
			rl.UnloadTexture(t.tex)
		}
	}
	a.stopArtwork()
}

func (a *player) stopAnalysis() {
	if a.cancel != nil {
		a.cancel()
		a.cancel = nil
	}
	a.measuring = false
}

func (a *player) prepareView() {
	if a.song == nil {
		return
	}
	t := a.current()
	if !a.sleeping && a.lines == nil {
		a.lines = lyrics(t.path)
	}
	if a.normalize && !t.indexed {
		a.assignTags(metadata(t))
	}
	measure := a.normalize && !t.hasGain && !t.measured
	// 响度分析同时生成波形，恢复窗口时复用尚未完成的扫描。
	if a.measuring || !measure && (a.sleeping || a.peaks.path == t.path) {
		return
	}
	a.stopAnalysis()
	ctx, cancel := context.WithCancel(context.Background())
	a.cancel = cancel
	a.measuring = measure
	go analyze(ctx, t.path, a.results, measure)
}
func (a *player) sleep(on bool) {
	if a.sleeping == on {
		return
	}
	a.sleeping = on
	pos, _ := a.position()
	if on {
		a.stopChime()
		a.cancelDrag()
		a.offset, a.returnSpeed = 0, 0
		a.liftByHand = 0
		a.held = nil
		a.asleepAt = pos
		a.stopArtwork()
		for j, t := range a.tracks {
			t.loading = false
			if j != a.at && t.tex.ID != 0 {
				rl.UnloadTexture(t.tex)
				t.tex = rl.Texture2D{}
				a.artRevision++
			}
		}
		if t := a.current(); !a.normalize || !a.measuring || t == nil || t.hasGain || t.measured {
			a.stopAnalysis()
		}
		return
	}
	a.startArtwork()
	a.prepareView()
	a.rotation = float32(math.Mod(float64(a.rotation)+(pos-a.asleepAt)*(2*math.Pi*100/180), 2*math.Pi))
	a.speed = flag(a.playing)
	a.reveal = 1
	a.previous = -1
	a.row = float32(a.line())
}

func (a *player) switchOutput(out endpoint, exclusive bool) {
	resume := a.playing
	last := a.output
	if resume {
		a.toggle()
	}
	exitAudio()
	a.deviceHz = 0
	a.output, a.exclusive = out, exclusive
	if resume {
		a.toggle()
		if !a.playing && out.id != last.id {
			a.output, a.exclusive = last, false
			a.toggle()
			if a.playing {
				a.notice("设备不可用，已恢复之前的输出")
			}
		}
	}
}
