package main

import (
	"context"
	"image"
	"image/png"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestSleepDuringCoverLoad(t *testing.T) {
	dir := t.TempDir()
	f, err := os.Create(filepath.Join(dir, "track.png"))
	if err != nil {
		t.Fatal(err)
	}
	err = png.Encode(f, image.NewRGBA(image.Rect(0, 0, 900, 900)))
	if e := f.Close(); e != nil {
		t.Fatal(e)
	}
	if err != nil {
		t.Fatal(err)
	}
	p := filepath.Join(dir, "track.flac")
	if err := os.WriteFile(p, nil, 0600); err != nil {
		t.Fatal(err)
	}
	a := newPlayer()
	defer a.close()
	for j := 0; j < cap(a.arts)+1; j++ {
		a.tracks = append(a.tracks, basic(p))
		a.request(j)
	}
	deadline := time.Now().Add(3 * time.Second)
	for len(a.arts) < cap(a.arts) && time.Now().Before(deadline) {
		time.Sleep(time.Millisecond)
	}
	if len(a.arts) != cap(a.arts) {
		t.Fatal("cover queue did not fill")
	}
	old := a.arts
	a.sleep(true)
	a.update(.016)
	if len(a.arts) != 0 || len(a.jobs) != 0 {
		t.Fatalf("sleep retains %d decoded covers and %d queued jobs", len(a.arts), len(a.jobs))
	}
	for _, track := range a.tracks {
		if track.loading {
			t.Fatal("sleep left a cover marked in flight")
		}
	}
	a.sleep(false)
	a.request(0)
	for r := range old {
		if r.pixels == nil {
			t.Fatal("fixture has no cover")
		}
	}
	select {
	case r := <-a.arts:
		if r.t != a.tracks[0] || r.pixels == nil {
			t.Fatal("stale or missing cover on wake")
		}
	case <-time.After(3 * time.Second):
		t.Fatal("worker did not resume")
	}
}

func TestSleepWithReplayGain(t *testing.T) {
	a := newPlayer()
	defer a.close()
	a.normalize = true
	a.append([]string{fixture(t, "flac")}, false)
	a.cancel()
	track := a.current()
	track.indexed, track.hasGain, track.replay = true, true, -4
	ctx, cancel := context.WithCancel(context.Background())
	a.cancel = cancel
	a.sleep(true)
	if ctx.Err() == nil {
		t.Fatal("waveform scan continued in background despite ReplayGain")
	}
}

func TestWakeKeepsLoudnessScan(t *testing.T) {
	a := newPlayer()
	defer a.close()
	a.normalize = true
	a.append([]string{fixture(t, "flac")}, false)
	a.cancel()
	ctx, cancel := context.WithCancel(context.Background())
	a.cancel = cancel
	a.sleep(true)
	a.sleep(false)
	if ctx.Err() != nil {
		t.Fatal("wake restarted the current loudness scan")
	}
}

func TestSearchResumesAfterSleep(t *testing.T) {
	a := newPlayer()
	defer a.close()
	p := filepath.Join(t.TempDir(), "missing.flac")
	for range 40 {
		a.tracks = append(a.tracks, basic(p))
	}
	a.find()
	a.indexTags()
	if !a.indexing {
		t.Fatal("no pending search")
	}
	a.sleep(true)
	if a.indexing || len(a.catalog) > 0 {
		t.Fatal("background search")
	}
	a.sleep(false)
	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		a.indexTags()
		if !a.indexing && a.tagCursor == len(a.tracks) {
			break
		}
		time.Sleep(time.Millisecond)
	}
	for j, track := range a.tracks {
		if !track.indexed {
			t.Fatalf("track %d skipped after wake", j)
		}
	}
}
