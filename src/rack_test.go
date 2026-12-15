package main

import (
	"testing"
	"time"
)

func TestDragHandoff(t *testing.T) {
	d := display{w: 1320, h: 828, k: 1.04}
	for _, n := range []int{2, 3, 11, 20} {
		for _, dir := range []float32{-1, 1} {
			for _, progress := range []float32{.18, .37, .50, .69, .91, 1} {
				a := player{at: 0, previous: -1, reveal: 1, rotation: 1.47, hovered: -1, tracks: make([]*track, n)}
				for j := range a.tracks {
					a.tracks[j] = &track{path: "test"}
				}
				for range 3 {
					a.held = append(a.held[:0], d.layout(&a)...)
					a.offset = dir * progress
					before := append([]jewel(nil), d.layout(&a)...)
					idx := wrap(a.at-int(dir), n)
					a.finishSlide(a.offset)
					if a.at != idx || a.reveal != progress {
						t.Fatal("timeline reset", a.at, a.reveal)
					}
					after := d.layout(&a)
					if len(before) != len(after) {
						t.Fatal("sleeve count changed")
					}
					for j, p := range before {
						q := after[j]
						if p.idx != q.idx || abs(p.x-q.x) > .001 || abs(p.y-q.y) > .001 || abs(p.h-q.h) > .001 || abs(p.extension-q.extension) > .0001 || abs(p.roll-q.roll) > .0001 {
							t.Fatal("release discontinuity", n, dir, progress, p, q)
						}
					}
				}
			}
		}
	}
}
func TestRackDynamics(t *testing.T) {
	for _, dt := range []float32{1. / 24, 1. / 60, 1. / 144} {
		for _, dir := range []float32{-1, 1} {
			a := player{offset: dragTravel(dir * .16)}
			for elapsed := float32(0); elapsed < .5; elapsed += dt {
				old := a.offset
				a.rewindSlide(dt)
				if a.offset*dir < 0 || abs(a.offset) > abs(old) {
					t.Fatal("reverse")
				}
			}
			if a.offset != 0 || a.returnSpeed != 0 || dragTravel(1.2*dir) != dir || abs(dragTravel(dir*.98)) < .98 {
				t.Fatal("settle", dt, dir, a.offset)
			}
		}
	}
	var a player
	now := time.Now()
	for j, want := range []int{0, 0, 0, -1, 0} {
		if got := a.wheelStep(.25, now.Add(time.Duration(j)*20*time.Millisecond)); got != want {
			t.Fatal(j, got)
		}
	}
	if a.wheelStep(-1, now.Add(time.Second)) != 1 || a.wheelStep(-1, now.Add(time.Second+time.Millisecond)) != 0 {
		t.Fatal("wheel burst")
	}
}
func TestRackChime(t *testing.T) {
	a := player{song: &source{}, at: 1, vol: .5}
	if !a.cueAllowed(0) || a.cueAllowed(1) || a.cueAllowed(-1) {
		t.Fatal("manual switch")
	}
	for _, toggle := range []*bool{&a.quietRack, &a.muted, &a.sleeping, &a.tray} {
		*toggle = true
		if a.cueAllowed(0) {
			t.Fatal("suppressed")
		}
		*toggle = false
	}
	a.listening = &listening{}
	if a.cueAllowed(0) {
		t.Fatal("capture")
	}
	a.listening = nil
	a.song = nil
	if a.cueAllowed(0) {
		t.Fatal("failed file")
	}
	x := rackChime()
	peak := func(lo, hi int) float32 {
		var p float32
		for _, v := range x[lo:hi] {
			p = max(p, abs(v))
		}
		return p
	}
	if x[0] != 0 || x[len(x)-1] != 0 || peak(0, 960) < .06 || peak(1152, 1800) < .06 || peak(0, len(x)) > .2 || peak(3840, len(x)) > .002 {
		t.Fatal("chime envelope")
	}
}
