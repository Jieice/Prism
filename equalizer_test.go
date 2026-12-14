package main

import (
	"math"
	"slices"
	"testing"
)

func TestSignal(t *testing.T) {
	flat := equalizer{}.design(48000)
	defer sendEQ(&flat, 48000, true)
	ref := []float32{-.98, .93, .024, -.189, 1, -1, 0, 0}
	for _, eq := range []equalizer{{}, {true, bands{}}, {false, profiles[3].gains}} {
		b := eq.design(48000)
		sendEQ(&b, 48000, true)
		data := slices.Clone(ref)
		filterSamples(data)
		if !slices.Equal(data, ref) {
			t.Fatal("bypass changed signal")
		}
	}
	worst := 0.
	for _, rate := range []int{8000, 44100, 48000, 96000, 192000} {
		for j, hz := range frequencies {
			for _, db := range []float32{-6, 4} {
				eq := equalizer{on: true}
				eq.gains[j] = db
				b := eq.design(rate)
				if hz >= float64(rate)*.49 {
					if b.n != 0 {
						t.Fatal("above Nyquist")
					}
					continue
				}
				sendEQ(&b, rate, true)
				samples := make([]float32, rate)
				for i := 0; i < len(samples)/2; i++ {
					samples[i*2] = float32(.23 * math.Sin(2*math.Pi*hz*float64(i)/float64(rate)))
				}
				filterSamples(samples)
				var out float64
				for k := len(samples) / 2; k < len(samples); k += 2 {
					if samples[k+1] != 0 {
						t.Fatal("right channel bleed")
					}
					out += float64(samples[k]) * float64(samples[k])
				}
				got := 20 * math.Log10(math.Sqrt(out/float64(rate/4)*2)/(.23*b.trim))
				worst = math.Max(worst, math.Abs(got-float64(db)))
				if math.IsNaN(got) || worst > .005 {
					t.Fatal(rate, hz, db, got)
				}
			}
		}
	}
	t.Logf("six bands, bypass, stereo separation, 8–192 kHz, peak gain error %.7f dB", worst)
}
func TestPresetChanges(t *testing.T) {
	const rate = 48000
	flat := equalizer{}.design(rate)
	sendEQ(&flat, rate, true)
	defer sendEQ(&flat, rate, true)
	peak := 0.
	for j := 0; j < 100; j++ {
		e := equalizer{true, profiles[j%len(profiles)].gains}
		if j%7 == 0 {
			e.gains = bands{6, -6, 6, -6, 6, -6}
		}
		b := e.design(rate)
		sendEQ(&b, rate, false)
		buf := make([]float32, 480)
		for k := range buf {
			buf[k] = float32(math.Copysign(1, math.Sin(float64(2*j+k)*.065)))
		}
		filterSamples(buf)
		for _, v := range buf {
			peak = math.Max(peak, math.Abs(float64(v)))
		}
	}
	if math.IsNaN(peak) || peak > 1 {
		t.Fatal("clipping", peak)
	}
	sendEQ(&flat, rate, false)
	buf := make([]float32, rate/10)
	filterSamples(buf)
	x := []float32{-.8, .8}
	filterSamples(x)
	if x[0] != -.8 || x[1] != .8 {
		t.Fatal("bypass after fades", x)
	}
	t.Logf("100 fast switches, peak %.6f, returned to original samples", peak)
}
