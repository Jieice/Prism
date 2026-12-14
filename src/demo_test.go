package main

import (
	"fmt"
	"os"
	"os/exec"
	"runtime"
	"syscall"
	"testing"
	"time"
	"unsafe"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// 直接读取隐藏窗口的帧缓冲，不采集桌面和系统音频。
func TestDemo(t *testing.T) {
	if os.Getenv("PRISM_DEMO") != "1" {
		t.Skip("local video")
	}
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	rl.SetTraceLogLevel(rl.LogWarning)
	window(true)
	defer rl.CloseWindow()
	mw, mh := rl.GetMonitorWidth(0), rl.GetMonitorHeight(0)
	rl.SetWindowSize(mw, mh)
	d := newDisplay()
	defer d.close()
	a := newPlayer()
	defer a.close()
	a.mute()
	// 指定独立演示目录时，只加载该目录，避免录进个人曲库。
	dir := os.Getenv("PRISM_DEMO_DIR")
	if dir == "" {
		dir = musicDir()
	}
	go gather([]string{dir}, a.files)
	const fps = 30
	const dt = 1. / fps
	step := func(i *input) { d.begin(); a.update(dt); d.render(a, i, dt) }
	for n := 0; n < 240; n++ {
		step(&input{})
		time.Sleep(4 * time.Millisecond)
		if len(a.tracks) > 2 && a.tracks[1].tex.ID != 0 && a.peaks.path != "" && n > 86 {
			break
		}
	}
	if len(a.tracks) < 3 || a.song == nil {
		t.Fatal("local music required")
	}
	a.seek(61)
	a.toggle()
	cmd := exec.Command("ffmpeg", "-loglevel", "error", "-y",
		"-f", "rawvideo", "-pix_fmt", "rgba", "-s", fmt.Sprintf("%dx%d", mw, mh), "-r", fmt.Sprint(fps), "-i", "pipe:0",
		"-an", "-vf", "scale='min(iw,1920)':-2:flags=lanczos", "-c:v", "libx264", "-preset", "veryfast", "-threads", "4",
		"-crf", "15", "-pix_fmt", "yuv420p", "-movflags", "+faststart", "../.work/Prism.mp4")
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
	cmd.Stderr = os.Stderr
	pipe, err := cmd.StdinPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err = cmd.Start(); err != nil {
		t.Fatal(err)
	}
	defer func() {
		pipe.Close()
		if err := cmd.Wait(); err != nil {
			t.Fatal(err)
		}
	}()
	start := time.Now()
	for n := 0; n < 435; n++ {
		time.Sleep(time.Until(start.Add(time.Duration(n) * time.Second / fps)))
		w, h, k := d.w, d.h, d.k
		i := &input{x: w * .5, y: h * .68}
		switch {
		case n >= 13 && n <= 26:
			i.x = w * .827
			i.y = h * .47
			i.down = n == 25
			i.pressed = n == 25
			i.released = n == 26
		case n >= 80 && n <= 104:
			i.x = w*.412 + min(h*.32, 260*k)*ease(80, 104, float32(n))
			i.y = h * .38
			i.pressed = n == 80
			i.down = n < 104
			i.released = n == 104
		case n == 105:
			if a.at != 0 || a.reveal < .96 {
				t.Fatal("drag replay", a.at, a.reveal)
			}
			a.seek(63)
		case n >= 145 && n <= 160:
			i.x = w * .431
			i.y = h * (.37 - .151*ease(145, 160, float32(n)))
			i.pressed = n == 145
			i.down = n < 160
			i.released = n == 160
		case n >= 161 && n < 306:
			i.x = w * (.47 + .315*arch(float32(n-161)/145))
			i.y = h * .58
		case n == 306:
			a.openEQ()
		case n == 325:
			i.x = w * .5
			i.y = h*.5 - 186*k
			i.pressed = true
		case n >= 347 && n <= 371:
			i.x = w*.5 - 265*k
			i.y = h*.5 + 63*k - 69*k*ease(347, 370, float32(n))
			i.pressed = n == 347
			i.down = n <= 370
			i.released = n == 371
		case n == 392:
			a.openEQ()
		}
		if n >= 255 && n < 304 {
			a.activity = time.Now().Add(-4 * time.Second)
		} else {
			a.activity = time.Now()
		}
		step(i)
		if n == 28 && a.at != 1 {
			t.Fatal("adjacent sleeve picking", a.at)
		}
		if n == 200 && !a.focus {
			t.Fatal("upward drag")
		}
		if n == 379 && (!a.eq.on || a.eq.gains[0] < 3) {
			t.Fatal("knob", a.eq)
		}
		im := rl.LoadImageFromScreen()
		if im.Width != int32(mw) || im.Height != int32(mh) {
			t.Fatal("dimensions", im.Width, im.Height)
		}
		_, err = pipe.Write(unsafe.Slice((*byte)(im.Data), int(im.Width*im.Height*4)))
		rl.UnloadImage(im)
		if err != nil {
			t.Fatal(err)
		}
	}
}
