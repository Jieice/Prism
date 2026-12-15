package main

import (
	"fmt"
	rl "github.com/gen2brain/raylib-go/raylib"
	"image"
	"image/png"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"testing"
	"time"
)

func snap(t *testing.T, name string) {
	im := rl.LoadImageFromScreen()
	defer rl.UnloadImage(im)
	px := rl.LoadImageColors(im)
	defer rl.UnloadImageColors(px)
	dst := image.NewRGBA(image.Rect(0, 0, int(im.Width), int(im.Height)))
	for n, c := range px {
		dst.SetRGBA(n%int(im.Width), n/int(im.Width), c)
	}
	f, err := os.Create(filepath.Join("../.work", name+".png"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if err = png.Encode(f, dst); err != nil {
		t.Fatal(err)
	}
}
func TestVisual(t *testing.T) {
	if os.Getenv("PRISM_TEST_SCENE") != "1" {
		t.Skip("local render")
	}
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	window(true)
	defer rl.CloseWindow()
	d := newDisplay()
	defer d.close()
	a := newPlayer()
	defer a.close()
	volume(0)
	go gather([]string{musicDir()}, a.files)
	frame := func(i *input) { d.begin(); a.update(1. / 60); d.render(a, i, 1./60) }
	wait := func(n int) {
		for range n {
			frame(&input{})
		}
	}
	start := time.Now()
	for time.Since(start) < 6*time.Second {
		frame(&input{})
		if len(a.tracks) > 0 && a.current().tex.ID != 0 && a.peaks.path != "" && a.frame > 65 {
			break
		}
		time.Sleep(3 * time.Millisecond)
	}
	if a.song == nil {
		t.Fatal("failed to read test music")
	}
	wait(50)
	fmt.Printf("ready %.3fs, %d files, %s, %d lyrics, %d frames\n", time.Since(start).Seconds(), len(a.tracks), a.current().title, len(a.lines), a.frame)
	a.seek(63.25)
	a.toggle()
	wait(6)
	snap(t, "shelf")
	checkActions := func() {
		frame(&input{x: d.w - 300*d.k, y: 37 * d.k, pressed: true})
		if a.identify == nil || !a.identify.system || a.listening != nil || a.pending != nil {
			t.Fatal("recognition must wait for consent")
		}
		frame(&input{pressed: true})
		frame(&input{x: 241 * d.k, y: 37 * d.k, pressed: true})
		if a.findArt == nil || a.findArt.done != nil {
			t.Fatal("cover search must wait for consent")
		}
		frame(&input{pressed: true})
		if a.identify != nil || a.findArt != nil {
			t.Fatal("close artwork dialog")
		}
	}
	checkActions()
	frame(&input{x: 760, y: 38, pressed: true})
	wait(63)
	if !a.focus || d.w != float32(rl.GetMonitorWidth(0)) {
		t.Fatal("immersive", d.w, d.h, a.focus)
	}
	// 在真正的全屏窗口里打开面板，确保同一帧的点击不会穿透。
	dir := t.TempDir()
	art, err := os.ReadFile("assets/view0.jpg")
	if err != nil {
		t.Fatal(err)
	}
	for j := range 10 {
		if err := os.WriteFile(filepath.Join(dir, fmt.Sprintf("%d.jpg", j)), art, 0600); err != nil {
			t.Fatal(err)
		}
	}
	frame(&input{x: 336 * d.k, y: 39 * d.k, pressed: true})
	if a.chooser == nil || !a.focus {
		t.Fatal("wallpaper panel")
	}
	a.chooser.open(dir)
	for until := time.Now().Add(3 * time.Second); !a.chooser.poll() && time.Now().Before(until); {
		time.Sleep(time.Millisecond)
	}
	frame(&input{x: d.w / 2, y: d.h / 2, wheel: -4})
	if a.chooser.start != 2 {
		t.Fatal("page")
	}
	frame(&input{x: d.w / 2, y: d.h/2 - 82*d.k, pressed: true})
	if a.chooser != nil || a.wallpaper != filepath.Join(dir, "2.jpg") || !a.focus {
		t.Fatal("pick image")
	}
	for until := time.Now().Add(3 * time.Second); d.wall.texture.ID == 0 && time.Now().Before(until); {
		wait(1)
	}
	if d.wall.texture.ID == 0 {
		t.Fatal("image render")
	}
	if ff, e := exec.LookPath("ffmpeg"); e == nil {
		video := filepath.Join(dir, "0.mp4")
		if out, e := exec.Command(ff, "-v", "error", "-f", "lavfi", "-i", "color=blue:size=640x360:rate=24:duration=1", "-f", "lavfi", "-i", "sine=frequency=778:duration=1", "-c:v", "libx264", "-c:a", "aac", video).CombinedOutput(); e != nil {
			t.Fatal(e, string(out))
		}
		a.activity = time.Now()
		wait(12)
		frame(&input{x: 336 * d.k, y: 39 * d.k, pressed: true})
		if a.chooser == nil || a.chooser.dir != dir {
			t.Fatal("reopen wallpaper")
		}
		for until := time.Now().Add(3 * time.Second); !a.chooser.poll() && time.Now().Before(until); {
			time.Sleep(time.Millisecond)
		}
		frame(&input{x: d.w / 2, y: d.h/2 - 44*d.k, pressed: true})
		if a.wallpaper != video {
			t.Fatal("pick video")
		}
		for until := time.Now().Add(3 * time.Second); !d.wall.video && time.Now().Before(until); {
			wait(1)
		}
		if !d.wall.video || d.wall.texture.ID == 0 {
			t.Fatal("video render")
		}
	}
	a.setScene(0)
	wait(2)
	frame(&input{x: 172 * d.k, y: 39 * d.k, pressed: true})
	k := min(d.k, d.h/640)
	frame(&input{x: d.w/2 + 168*k, y: d.h/2 + 193*k, pressed: true})
	if !a.reversed {
		t.Fatal("reverse")
	}
	frame(&input{x: d.w/2 + 168*k, y: d.h/2 + 193*k, pressed: true})
	frame(&input{x: d.w/2 + 168*k, y: d.h/2 + 146*k, pressed: true})
	if a.chooser == nil || !a.options {
		t.Fatal("settings picker")
	}
	frame(&input{pressed: true})
	if !a.options || a.chooser != nil {
		t.Fatal("close picker")
	}
	a.updates.result = make(chan updateResult, 1)
	frame(&input{x: d.w/2 + 126*k, y: d.h/2 - 264*k, pressed: true})
	if !a.updates.visible {
		t.Fatal("check update")
	}
	a.updates.result <- updateResult{}
	a.updates.poll()
	frame(&input{x: d.w / 2, y: d.h/2 + 73*d.k, pressed: true})
	if a.updates.visible || !a.options {
		t.Fatal("update close")
	}
	a.options = false
	a.activity = time.Now().Add(-4 * time.Second)
	wait(80)
	if a.chrome != 0 || !rl.IsCursorHidden() {
		t.Fatal("fade", a.chrome)
	}
	snap(t, "focus")
	a.setWide(false)
	wait(3)
	// 纯色封面只能改变唱标，不能染到黑胶外圈。
	saved := a.current().tex
	centerX, _, scale := d.discSize(a)
	for _, advanced := range []bool{false, true} {
		a.advanced = advanced
		var samples [2][2]C4
		for j, col := range []C4{rl.Red, rl.Blue} {
			a.current().tex = texture(rl.GenImageColor(64, 64, col))
			wait(2)
			im := rl.LoadImageFromTexture(d.deck.samples.Texture)
			if im == nil {
				t.Fatal("deck frame")
			}
			for k, dx := range []float32{-.08, -.36} {
				samples[j][k] = rl.GetImageColor(*im, int32(2*(centerX-float32(int(centerX-.69*scale))+scale*dx)), im.Height-int32(scale))
			}
			rl.UnloadImage(im)
			rl.UnloadTexture(a.current().tex)
			a.current().tex = saved
		}
		if int(samples[0][0].R)-int(samples[1][0].R) < 75 || absInt(int(samples[0][1].R)-int(samples[1][1].R)) > 12 {
			t.Fatal("vinyl label", advanced, samples)
		}
	}
	a.advanced = false
	wait(2)
	if d.deck.shadows.ID != 0 {
		t.Fatal("shadow buffer still allocated")
	}
	if d.w == 1920 && d.h == 1080 && (!rl.IsRenderTextureValid(d.deck.samples) || d.deck.samples.Texture.Width != 2*int32(1.58*scale+3) || d.deck.samples.Texture.Height != 2*int32(1.14*scale+3)) {
		t.Fatal("missing deck supersampling")
	}
	for _, light := range []int{1, 2, 0} {
		a.light = light
		wait(2)
		if d.ambience != light || !rl.IsTextureValid(d.environment) || d.deck.mesh.VaoID == 0 || d.background.ID != 0 || d.cabinet.ID != 0 || d.guard.ID != 0 {
			t.Fatal("listening room", light)
		}
	}
	coverID := a.current().tex.ID
	d.releaseRoom()
	if d.environment.ID != 0 || d.deck.samples.ID != 0 || d.deck.material.Maps != nil {
		t.Fatal("listening room resources still active")
	}
	wait(2)
	if d.deck.mesh.VaoID == 0 || d.environment.ID == 0 || a.current().tex.ID != coverID {
		t.Fatal("room restore")
	}
	a.activity = time.Now()
	wait(50)
	snap(t, "active")
	if a.chrome != 1 || rl.IsCursorHidden() {
		t.Fatal("wake")
	}
	// 暂停到歌词滚动稳定，避免测试在换行过程中点到上一句。
	a.toggle()
	wait(48)
	if j := a.line() + 1; j < len(a.lines) {
		frame(&input{x: d.w * .61, y: d.h*.154 + min(d.h*.066, 57*d.k), pressed: true})
		if delta := a.song.time() - a.lines[j].sec; delta < -.005 || delta > .4 {
			t.Fatal("click lyric", delta)
		}
	}
	a.toggle()
	frame(&input{x: d.w - 96*d.k, y: 39 * d.k, pressed: true})
	wait(92)
	if a.focus || d.w != 1320 || d.h != 828 || d.environment.ID != 0 || d.deck.samples.ID != 0 {
		t.Fatal("restore", d.w, d.h)
	}
	frame(&input{x: 1058, y: 750, pressed: true})
	wait(20)
	if a.tracks[1].tex.ID == 0 {
		t.Fatal("neighbor cover evicted")
	}
	if !a.tuning {
		t.Fatal("open EQ")
	}
	frame(&input{x: 660, y: 220, pressed: true})
	wait(35)
	if !a.eq.on {
		t.Fatal("EQ preset")
	}
	snap(t, "eq")
	frame(&input{x: 885, y: 670, pressed: true})
	if !a.normalize {
		t.Fatal("normalization")
	}
	frame(&input{x: 885, y: 670, pressed: true})
	if a.normalize {
		t.Fatal("normalization off")
	}
	for _, pt := range []struct {
		x   float32
		idx int
	}{{468, 1}, {756, 4}, {660, 3}} {
		frame(&input{x: pt.x, y: 220, pressed: true})
		if a.eq.gains != profiles[pt.idx].gains {
			t.Fatal("preset", pt.idx, a.eq)
		}
	}
	if a.eq.gains != profiles[3].gains {
		t.Fatal("vocal profile")
	}
	frame(&input{x: 384, y: 478, pressed: true, down: true})
	frame(&input{x: 384, y: 378, down: true})
	frame(&input{x: 384, y: 378, released: true})
	if a.eq.gains[0] != 6 || a.drag != "" {
		t.Fatal("gain slider", a.eq)
	}
	frame(&input{x: 384, y: 480, wheel: -1})
	if a.eq.gains[0] != 5.5 {
		t.Fatal("fine adjustment", a.eq)
	}
	for _, on := range []bool{false, true} {
		frame(&input{x: 927, y: 162, pressed: true})
		if a.eq.on != on || a.eq.gains[0] != 5.5 {
			t.Fatal("bypass switch", a.eq)
		}
	}
	frame(&input{x: 961, y: 615, pressed: true})
	if a.eq != (equalizer{}) {
		t.Fatal("reset", a.eq)
	}
	frame(&input{x: 55, y: 750, pressed: true})
	if a.tuning {
		t.Fatal("outside click")
	}
	frame(&input{x: 660, y: 750, pressed: true, down: true})
	if a.playing {
		t.Fatal("pause")
	}
	frame(&input{x: 660, y: 681, pressed: true, down: true})
	frame(&input{x: 660, y: 681, released: true})
	if x := a.song.time() / a.song.length; x < .48 || x > .52 {
		t.Fatal("seek", x)
	}
	frame(&input{x: 660, y: 38, pressed: true})
	wait(42)
	if !a.showLyrics {
		t.Fatal("lyrics")
	}
	snap(t, "lyrics")
	frame(&input{x: 1276, y: 750, pressed: true})
	wait(30)
	if !a.list {
		t.Fatal("list")
	}
	snap(t, "list")
	a.list = false
	a.showLyrics = false
	wait(38)
	frame(&input{x: 745, y: 752, pressed: true})
	if a.at != 1 {
		t.Fatal("next")
	}
	wait(40)
	snap(t, "lift")
	wait(65)
	snap(t, "second")
	a.selectTrack(2, 0, false)
	wait(105)
	snap(t, "third") // 无声验证列表选择、音量、拖动、自动换曲和尾曲的三种行为。
	a.list = true
	wait(24)
	frame(&input{x: 1050, y: 189, pressed: true})
	if a.at != 1 || !a.playing || a.list {
		t.Fatal("queue selection")
	}
	a.toggle()
	wait(30)
	frame(&input{x: 660, y: 300, pressed: true, down: true})
	frame(&input{x: 519, y: 300, down: true})
	dragProgress := abs(a.offset)
	frame(&input{x: 513, y: 300, released: true})
	if a.reveal != dragProgress || dragProgress < .4 {
		t.Fatal("replayed drag", dragProgress, a.reveal)
	}
	if a.at != 2 {
		t.Fatal("shelf drag")
	}
	wait(45)
	frame(&input{x: 550, y: 300, pressed: true, down: true})
	frame(&input{x: 900, y: 300, down: true})
	frame(&input{x: 900, y: 300, released: true})
	if a.at != 1 || a.reveal != 1 {
		t.Fatal("completed drag restarted", a.at, a.reveal)
	}
	wait(2)
	if a.at != 1 {
		t.Fatal("extra skip")
	}
	for mode := 0; mode < 3; mode++ {
		a.mode = mode
		a.selectTrack(len(a.tracks)-1, 0, false)
		a.seek(a.song.length - .1)
		a.toggle()
		deadline := time.Now().Add(2 * time.Second)
		for a.playing && a.song.time() > a.song.length-.5 && time.Now().Before(deadline) {
			frame(&input{})
			time.Sleep(8 * time.Millisecond)
		}
		if mode == 0 && a.at != 0 || mode > 0 && a.at != len(a.tracks)-1 || a.playing != (mode != 1) {
			t.Fatalf("end mode %v at %v playing %v", mode, a.at, a.playing)
		}
		if a.playing {
			a.toggle()
		}
	}
	frame(&input{x: 1207, y: 750, pressed: true, down: true})
	frame(&input{x: 1207, y: 750, released: true})
	if a.vol < .45 || a.vol > .8 {
		t.Fatal("volume")
	}
	a.mute()
	if !a.muted {
		t.Fatal("mute")
	}
	a.setVol(.68)
	a.notice("已添加音乐")
	for _, tc := range []struct {
		x, steps float32
		want     string
	}{{1207, 1, "69%"}, {1127, -1, "68%"}, {1207, -3, "65%"}, {1207, 0, "65%"}, {1207, 100, "100%"}, {1127, -120, "0%"}, {1127, 1, "1%"}} {
		in := &input{x: tc.x, y: 750, wheel: tc.steps}
		frame(in)
		if !in.volumeTip || in.tip != tc.want || in.tx < 1150 || in.tx > 1233 {
			t.Fatal("volume tooltip", tc, *in)
		}
	}
	a.until = time.Time{}
	a.nudgeVolume(1)
	in := &input{}
	frame(in)
	if in.tip != "2%" {
		t.Fatal("keyboard volume", *in)
	}
	a.volumeUntil = time.Now().Add(-time.Second)
	in = &input{}
	frame(in)
	if in.volumeTip {
		t.Fatal("stuck tooltip")
	}
	a.mute()
	a.mode = 0
	rl.SetWindowSize(840, 570)
	wait(102)
	if d.w != 840 || d.h != 570 {
		t.Fatal("resize", d.w, d.h)
	}
	snap(t, "compact")
	checkActions()
	in = &input{x: 732, y: 516, wheel: 1}
	frame(in)
	if in.tip != "1%" || a.muted {
		t.Fatal("compact mute wheel", *in)
	}
	volume(0)
	frame(&input{x: 420, y: 196, pressed: true, down: true})
	frame(&input{x: 420, y: 114, down: true})
	frame(&input{x: 420, y: 114, released: true})
	wait(90)
	if !a.focus || a.journey != 1 {
		t.Fatal("take sleeve by dragging up")
	}
	a.back()
	wait(90)
	if a.focus || a.journey != 0 || d.w != 840 {
		t.Fatal("restore compact")
	}
	before := len(a.tracks)
	a.add([]string{"../.work/samples"})
	deadline := time.Now().Add(3 * time.Second)
	for len(a.tracks) == before && time.Now().Before(deadline) {
		frame(&input{})
		time.Sleep(1 * time.Millisecond)
	}
	if len(a.tracks) != before+4 || a.at != before {
		t.Fatal("folder import", len(a.tracks), before, a.at)
	}
	a.append([]string{a.current().path}, false)
	if len(a.tracks) != before+4 {
		t.Fatal("deduplicate")
	}
	fmt.Println("playback, resizing, modes, import and de-duplication verified")
}
