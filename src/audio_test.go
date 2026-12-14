package main

import (
	"fmt"
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestSound(t *testing.T) {
	defer exitAudio()
	volume(0)
	for _, dir := range []string{musicDir(), "../.work/samples"} {
		files, _ := os.ReadDir(dir)
		for _, f := range files {
			ext := strings.ToLower(filepath.Ext(f.Name()))
			if ext != ".flac" && ext != ".wav" && ext != ".ogg" && ext != ".mp3" {
				continue
			}
			p := filepath.Join(dir, f.Name())
			s := openAudio(p)
			if s == nil {
				t.Errorf("open %s", p)
				continue
			}
			if !s.seek(s.length * .4) {
				t.Error("seek", p)
			}
			samples := make([]float32, 16384)
			n := s.read(samples)
			var peak float64
			for _, v := range samples {
				peak = max(peak, math.Abs(float64(v)))
			}
			if n < 1 || peak < .00001 {
				t.Error("silent", p)
			}
			before := s.time()
			if !s.play() {
				t.Error("device", p)
			}
			time.Sleep(180 * time.Millisecond)
			s.pause()
			after := s.time()
			fmt.Printf("%s %d/%d %.3fs  peak %.3f  device %.3fs\n", f.Name(), s.rate, s.depth, s.length, peak, after-before)
			if after <= before {
				t.Error("no advance", p)
			}
			time.Sleep(20 * time.Millisecond)
			if s.time() != after {
				t.Error("pause", p)
			}
			s.close()
		}
	}
}
