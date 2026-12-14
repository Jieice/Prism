package main

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestBackground(t *testing.T) {
	dir := "../.work/samples"
	paths, _ := filepath.Glob(dir + "/*.wav")
	if len(paths) == 0 {
		t.Skip("fixture absent")
	}
	a := newPlayer()
	defer a.close()
	a.mute()
	a.sleep(true)
	other, _ := filepath.Glob(dir + "/*.flac")
	if len(other) == 0 {
		t.Skip("fixture absent")
	}
	a.append([]string{paths[0], other[0]}, false)
	a.seek(a.song.length - .17)
	a.toggle()
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) && a.at == 0 {
		time.Sleep(15 * time.Millisecond)
		a.update(.015)
	}
	if a.at != 1 || !a.playing || a.cancel != nil || len(a.jobs) > 0 || len(a.arts) > 0 || a.frame != 0 || a.reveal != 0 {
		t.Fatal("background work", a.at, a.playing, a.cancel != nil, len(a.jobs), a.frame)
	}
	time.Sleep(100 * time.Millisecond)
	if a.song.time() <= 0 {
		t.Fatal("audio stalled")
	}
	a.sleep(false)
	if a.cancel == nil || a.reveal != 1 {
		t.Fatal("restore")
	}
}
func TestDeviceSwitch(t *testing.T) {
	if os.Getenv("PRISM_TEST_OUTPUTS") != "1" {
		t.Skip("local device test")
	}
	a := newPlayer()
	defer a.close()
	a.mute()
	a.sleep(true)
	paths, _ := filepath.Glob("../.work/samples/*.wav")
	if len(paths) == 0 {
		t.Skip("fixture absent")
	}
	a.append(paths, false)
	a.toggle()
	for j, out := range outputs() {
		a.switchOutput(out, false)
		before := a.song.time()
		time.Sleep(140 * time.Millisecond)
		if !a.playing || a.song.time() <= before || a.output.id != out.id {
			t.Fatal("switch", j)
		}
		t.Logf("output %d stream %d Hz", j, streamRate())
	}
	a.switchOutput(endpoint{}, false)
	a.switchOutput(endpoint{"invalid", "test"}, false)
	if !a.playing || a.output.id != "" {
		t.Fatal("device fallback")
	}
}
