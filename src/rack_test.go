package main

import "testing"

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
