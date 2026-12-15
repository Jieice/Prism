package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"
)

func TestMonitorDrag(t *testing.T) {
	a := newPlayer()
	defer a.close()
	a.focus = true
	a.journey = 1
	d := display{w: 1920, h: 1080, k: 1}
	normal := [4]float32{1, 0, 0, 1}
	swap := [4]float32{0, 1, 1, 0}
	if a.matrix() != normal {
		t.Fatal(a.matrix())
	}
	for _, wide := range []bool{true, false} {
		a.setWide(wide)
		x, y, h := d.monitorLayout(a, a.monitors[0])
		y -= h * .5
		grab := func() {
			if !d.interact(a, &input{x: x, y: y, pressed: true, down: true}) || a.drag != "speaker" {
				t.Fatal("grab")
			}
		}
		grab()
		d.interact(a, &input{x: d.w * .5, y: y - 100, down: true})
		if a.matrix() == normal {
			t.Fatal("field unchanged")
		}
		a.openEQ()
		a.openEQ()
		if a.matrix() != normal || a.drag != "" {
			t.Fatal("cancel")
		}
		grab()
		d.interact(a, &input{x: d.w - x, y: y, released: true})
		if a.matrix() != swap || a.drag != "" {
			t.Fatal("swap", a.matrix())
		}
		a.focus = false
		if a.matrix() != normal {
			t.Fatal("exit")
		}
		a.focus = true
		d.interact(a, &input{x: x, y: y, right: true})
		if a.matrix() != normal {
			t.Fatal("reset")
		}
		grab()
		d.interact(a, &input{x: d.w*.5 + d.w*a.monitorSpan()*.68, y: y - 150, released: true})
		if a.monitors[0].depth != -1 || a.monitors[0].x <= 0 {
			t.Fatal(a.monitors)
		}
		m := a.matrix()
		if m[0]+m[1] > 1.00001 || m[2]+m[3] > 1.00001 {
			t.Fatal(m)
		}
		a.setWide(!wide)
		for _, s := range a.monitors {
			xx, yy, hh := d.monitorLayout(a, s)
			if xx < hh*.3 || xx > d.w-hh*.3 || yy < hh || yy > d.h {
				t.Fatal("outside")
			}
		}
		a.resetMonitors()
	}
}
func TestDeckControls(t *testing.T) {
	a := newPlayer()
	defer a.close()
	a.append([]string{fixture(t, "wav")}, false)
	a.focus = true
	a.journey = 1
	d := display{w: 1920, h: 1080, k: 1}
	for _, wide := range []bool{true, false} {
		a.setWide(wide)
		x, y, h := d.discSize(a)
		knob := func(u float32, i input) {
			i.x = x + u*1.095*h
			i.y = y + .234*h
			if !d.interact(a, &i) {
				t.Fatal("missed control", u)
			}
		}
		a.setVol(.45)
		knob(.656, input{wheel: 1})
		if abs(a.vol-.47) > .001 {
			t.Fatal(a.vol)
		}
		knob(.656, input{right: true})
		if !a.muted {
			t.Fatal("mute")
		}
		knob(.512, input{wheel: -1})
		if a.balance >= 0 {
			t.Fatal("pan")
		}
		knob(.512, input{right: true})
		if a.balance != 0 {
			t.Fatal("center")
		}
		a.seek(0)
		d.interact(a, &input{x: x + .71*h, y: y + .03*h, pressed: true, down: true})
		if a.drag != "fader" || abs(a.scrub-.5) > .02 || a.song.time() != 0 {
			t.Fatal("scrub", a.scrub)
		}
		d.interact(a, &input{x: x + .73*h, y: y + .084*h, released: true})
		if a.drag != "" || abs(float32(a.song.time()/a.song.length)-.75) > .02 {
			t.Fatal(a.song.time())
		}
		knob(-.505, input{pressed: true})
		if !a.playing {
			t.Fatal("start")
		}
		knob(-.505, input{pressed: true})
		if a.playing {
			t.Fatal("pause")
		}
	}
}
func TestLocalWallpaper(t *testing.T) {
	for _, path := range []string{"relative.jpg", "https://example.invalid/cover.png", "//host/share/a.mp4", "C:/a.jpg:stream.png", "C:/a.flac"} {
		if validWallpaper(path) {
			t.Fatal(path)
		}
	}
	path, _ := filepath.Abs("assets/view0.jpg")
	if !validWallpaper(path) || readPicture(path).width == 0 {
		t.Fatal("view")
	}
	if os.Getenv("PRISM_TEST_SCENE") != "1" {
		t.Skip("local video")
	}
	ff, err := exec.LookPath("ffmpeg")
	if err != nil {
		t.Skip("missing fixture generator")
	}
	path = filepath.Join(t.TempDir(), "含音轨.mp4")
	cmd := exec.Command(ff, "-loglevel", "error", "-f", "lavfi", "-i", "color=red:size=640x360:rate=24:duration=1,drawbox=x=0:y=180:w=640:h=180:color=blue:t=fill", "-f", "lavfi", "-i", "sine=frequency=778:duration=1", "-c:v", "libx264", "-c:a", "aac", path)
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatal(err, string(out))
	}
	s := openWall(path)
	defer func() {
		close(s.stop)
		for range s.frames {
		}
	}()
	prev := -time.Second
	for j := 0; j < 50; j++ {
		select {
		case f, ok := <-s.frames:
			if !ok || !f.video || f.width != 640 || f.height != 360 || f.at <= prev || f.pixels[2] < 200 || f.pixels[len(f.pixels)-4] < 200 {
				t.Fatal("frame", j, f.at, "opened", ok, "size", f.width, f.height)
			}
			prev = f.at
			s.next <- 0
		case <-time.After(5 * time.Second):
			t.Fatal("video timeout")
		}
	}
	if prev < 2*time.Second {
		t.Fatal("loop", prev)
	}
}
