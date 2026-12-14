package main

import (
	"context"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"testing"
)

func TestLoudness(t *testing.T) {
	for _, rate := range []int{44100, 48000} {
		meter := newMeter(rate)
		buf := make([]float32, rate*4)
		meter.feed(buf)
		if !math.IsInf(meter.integrated(), -1) {
			t.Fatal("silence")
		}
		for i := range buf {
			buf[i] = .5 * float32(math.Sin(2*math.Pi*1000*float64(i/2)/float64(rate)))
		}
		meter = newMeter(rate)
		for len(buf) > 0 {
			n := min(8192, len(buf))
			meter.feed(buf[:n])
			buf = buf[n:]
		}
		db := meter.integrated()
		if math.Abs(db+6.05) > .08 || math.Abs(db+20*math.Log10(float64(attenuation(db)))+14) > .001 || attenuation(-26) != 1 {
			t.Fatal(rate, db)
		}
		t.Logf("%d Hz stereo tone %.3f LUFS", rate, db)
	}
}

func TestLocalLoudness(t *testing.T) {
	if os.Getenv("PRISM_TEST_LOUDNESS") != "1" {
		t.Skip("local FFmpeg comparison")
	}
	paths, _ := filepath.Glob(filepath.Join(musicDir(), "*.flac"))
	db := regexp.MustCompile("I:[ ]+(-?[0-9.]+) LUFS")
	maxDiff := 0.
	for _, p := range paths {
		out := make(chan envelope, 1)
		analyze(context.Background(), p, out, true)
		select {
		case e := <-out:
			log, err := exec.Command("ffmpeg", "-nostats", "-hide_banner", "-i", p, "-vn", "-af", "ebur128=framelog=verbose", "-f", "null", "-").CombinedOutput()
			if err != nil {
				t.Fatal(err)
			}
			found := db.FindAllSubmatch(log, -1)
			if len(found) == 0 {
				t.Fatal("integrated loudness missing")
			}
			ref, err := strconv.ParseFloat(string(found[len(found)-1][1]), 64)
			if err != nil {
				t.Fatal(err)
			}
			maxDiff = max(maxDiff, math.Abs(ref-e.loudness))
		default:
			t.Fatal("no analysis")
		}
	}
	t.Logf("%d files, max difference %.3f LU", len(paths), maxDiff)
	if len(paths) == 0 {
		t.Skip("FLAC files absent")
	}
	if maxDiff > .15 {
		t.Fatal("loudness difference", maxDiff)
	}
}
