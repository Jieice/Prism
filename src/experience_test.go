package main

import (
	rl "github.com/gen2brain/raylib-go/raylib"
	"golang.org/x/sys/windows"
	"math"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"testing"
	"time"
	"unsafe"
)

func fixture(t *testing.T, ext string) string {
	t.Helper()
	files, _ := filepath.Glob("../.work/samples/*." + ext)
	if len(files) == 0 {
		t.Skip("fixture absent")
	}
	p, _ := filepath.Abs(files[0])
	return p
}
func TestLibrarySession(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "Prism.json")
	pl := filepath.Join(dir, "清单.m3u8")
	a := newPlayer()
	defer a.close()
	a.sleep(true)
	a.loadPrefs(path)
	a.mute()
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Fatal("unexpected state")
	}
	paths := []string{fixture(t, "wav"), fixture(t, "flac")}
	a.append(paths, false)
	a.tracks[1].album = "夜色"
	a.query = "夜色"
	if !slices.Equal(a.filtered(), []int{1}) {
		t.Fatal("album search")
	}
	a.favorite(a.tracks[1])
	a.starred = true
	a.query = ""
	if !slices.Equal(a.filtered(), []int{1}) {
		t.Fatal("favorites")
	}
	if e := exportList(pl, a.tracks, []int{1, 0}); e != nil {
		t.Fatal(e)
	}
	if !slices.Equal(readPlaylist(pl), []string{paths[1], paths[0]}) {
		t.Fatal(readPlaylist(pl))
	}
	if e := os.WriteFile(pl, []byte("\ufeff#EXTM3U\nhttps://example.invalid/test.flac\n\\\\invalid\\share\\music.mp3\n"+paths[1]+"\n"), 0600); e != nil {
		t.Fatal(e)
	}
	if !slices.Equal(readPlaylist(pl), paths[1:]) {
		t.Fatal("external reference")
	}
	a.add([]string{pl})
	for until := time.Now().Add(time.Second); len(a.queue) == 0 && time.Now().Before(until); {
		a.update(.01)
		time.Sleep(time.Millisecond)
	}
	if !slices.Equal(a.queue, []int{1}) {
		t.Fatal("playlist order")
	}
	a.step(1, false)
	if a.at != 1 {
		t.Fatal("escaped queue")
	}
	a.order(nil)
	a.selectTrack(1, 1, false)
	a.seek(.85)
	a.vol = .43
	a.delay = 300
	a.eq = equalizer{true, profiles[4].gains}
	a.freq[1] = 190
	a.q[1] = 1.8
	a.balance = .11
	a.advanced, a.quietRack = true, true
	a.reverseChannels(true)
	a.wallpaper = filepath.Join(dir, "全景.mp4")
	if e := a.savePrefs(true); e != nil {
		t.Fatal(e)
	}
	b := newPlayer()
	defer b.close()
	b.sleep(true)
	b.loadPrefs(path)
	b.append(paths, false)
	if !b.reversed || !b.wideView || b.wallpaper != a.wallpaper || !b.advanced || !b.quietRack || !b.remember || !b.muted || b.vol != a.vol || b.eq != a.eq || b.delay != 300 || b.at != 1 || !b.current().favorite || math.Abs(b.song.time()-.85) > .001 || b.balance != a.balance || b.q != a.q || b.freq != a.freq || b.playing {
		t.Fatal("session restore")
	}
	if e := b.savePrefs(false); e != nil {
		t.Fatal(e)
	}
	c := newPlayer()
	defer c.close()
	c.loadPrefs(path)
	if c.reversed || c.wallpaper != "" || c.remember || len(c.favorites) > 0 || c.resumePath != "" {
		t.Fatal("disable memory")
	}
}
func TestSeamAndTimer(t *testing.T) {
	a := newPlayer()
	defer a.close()
	a.sleep(true)
	a.mute()
	a.append([]string{fixture(t, "wav"), fixture(t, "flac")}, false)
	a.seek(a.song.length - .32)
	a.toggle()
	a.preload()
	if a.nextSong == nil {
		t.Fatal("no preload")
	}
	next := a.nextSong
	time.Sleep(420 * time.Millisecond)
	if next.time() <= 0 || a.at != 0 || !a.syncSong(false) || a.song != next || a.at != 1 {
		t.Fatal("callback handoff")
	}
	for n := 0; n < 10; n++ {
		a.update(.016)
		a.seek(.25)
		a.update(.02)
		a.step(1, false)
		if !a.playing {
			t.Fatal("rapid switch")
		}
	}
	a.setTimer(15)
	a.deadline = time.Now().Add(7500 * time.Millisecond)
	if abs(a.sleepGain()-.5) > .01 {
		t.Fatal("sleep gain")
	}
	a.timerTick(a.deadline)
	if a.playing || !a.deadline.IsZero() || a.vol != .68 || !a.muted {
		t.Fatal("timer reset")
	}
}
func TestReplayAndFilters(t *testing.T) {
	for s, want := range map[string]float64{"-4.20 dB": -4.2, "+3.20 dB": 0} {
		v, ok := replayGain(map[string]any{"REPLAYGAIN_TRACK_GAIN": s})
		if !ok || v != want {
			t.Fatal(v, ok)
		}
	}
	if _, ok := replayGain(map[string]any{"replaygain_track_gain": "NaN"}); ok {
		t.Fatal("invalid gain")
	}
	eq := equalizer{true, bands{4}}
	b := eq.parametric(48000, bands{1100}, bands{3})
	if math.Abs(b.response(1100, 48000)-4) > .001 || b.response(500, 48000) > .5 {
		t.Fatal("parametric")
	}
}
func TestWindowsStudio(t *testing.T) {
	if os.Getenv("PRISM_TEST_SCENE") != "1" {
		t.Skip("local render")
	}
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	rl.SetTraceLogLevel(rl.LogWarning)
	window(true)
	defer rl.CloseWindow()
	d := newDisplay()
	defer d.close()
	a := newPlayer()
	defer a.close()
	a.mute()
	a.media = mediaConnect()
	defer mediaClose()
	if !drawCaption("Evening light", "傍晚的微光", false) || !drawCaption("单行歌词", "", false) {
		t.Fatal("layered lyrics")
	}
	t.Log("media", a.media, "mix rate", mixRate(endpoint{}))
	if !a.media || mixRate(endpoint{}) < 1000 {
		t.Error("Windows integration")
	}
	a.append([]string{fixture(t, "wav"), fixture(t, "flac")}, false)
	h := uintptr(unsafe.Pointer(rl.GetWindowHandle()))
	send := windows.NewLazySystemDLL("user32.dll").NewProc("SendMessageW")
	send.Call(h, 0x319, h, 11<<16)
	if !a.actions() || a.at != 1 {
		t.Fatal("media command")
	}
	step := func(in *input) { d.begin(); a.update(.016); d.render(a, in, .016) }
	wait := func(n int) {
		for range n {
			step(&input{})
		}
	}
	wait(95)
	a.options = true
	wait(2)
	snap(t, "settings")
	for _, wide := range []bool{false, true} {
		k := min(d.k, d.h/640)
		step(&input{x: d.w*.5 + mix(-64, 38, flag(wide))*k, y: d.h*.5 + 146*k, pressed: true})
		if a.wideView != wide {
			t.Fatal("layout", wide)
		}
	}
	a.options = false
	a.flipSleeve()
	wait(56)
	snap(t, "liner")
	if a.flip != 1 {
		t.Fatal("flip")
	}
	a.flipSleeve()
	wait(44)
	a.find()
	a.query = "flac"
	a.dirty = true
	wait(34)
	if len(a.filtered()) != 1 {
		t.Fatal("search")
	}
	a.openList()
	wait(40)
	a.showLyrics = true
	a.lines = parseLyrics([]byte("[00:00]<00:00>Light <00:01>and rain\n[00:00]光与雨\n[00:01.6]Moon\n[00:01.6]月亮"))
	a.seek(.6)
	a.delay = 200
	wait(50)
	snap(t, "verse")
	step(&input{x: d.w * .708, y: d.h*.367 + min(68*d.k, d.h*.081), pressed: true})
	if math.Abs(a.song.time()-1.8) > .001 || a.line() != 1 {
		t.Fatal("lyric shift")
	}
	a.openEQ()
	wait(25)
	step(&input{x: d.w/2 + 143*d.k, y: d.h/2 + 193*d.k, pressed: true})
	if !a.editing {
		t.Fatal("advanced EQ")
	}
	wait(2)
	snap(t, "params")
	a.openEQ()
	wait(22)
	a.miniMode()
	wait(10)
	step(&input{x: 196, y: 284})
	snap(t, "mini")
	if d.w != 392 || d.h != 320 {
		t.Fatal("mini dimensions", d.w, d.h)
	}
	for range 2 {
		send.Call(h, 0x201, 1, 100<<16|100)
		send.Call(h, 0x202, 0, 100<<16|100)
	}
	a.actions()
	wait(6)
	if d.w != 1320 || d.h != 828 || a.mini {
		t.Fatal("restore mini", d.w, d.h)
	}
	a.hideTray()
	if !a.tray {
		t.Fatal("tray icon")
	}
	send.Call(h, 0x8000+61, 7, 0)
	if !a.actions() || !a.exit {
		t.Fatal("tray command")
	}
}
