package main

import (
	rl "github.com/gen2brain/raylib-go/raylib"
	"math"
)

func icon(id string, x, y, k float32, col C4) {
	x, y = float32(math.Round(float64(x))), float32(math.Round(float64(y)))
	k = max(.97, k)
	thickness := max(2, float32(math.Round(float64(1.86*k))))
	snap := func(p float32) float32 { return float32(math.Round(float64(p*k-thickness/2))) + thickness/2 }
	stroke := func(p ...float32) {
		for j := range p {
			p[j] = snap(p[j])
		}
		for i := 0; i+3 < len(p); i += 2 {
			line(x+p[i], y+p[i+1], x+p[i+2], y+p[i+3], thickness, col)
			circle(x+p[i+2], y+p[i+3], thickness/2, col)
		}
		circle(x+p[0], y+p[1], thickness/2, col)
	}
	switch id {
	case "more":
		for _, j := range []float32{-7, 0, 7} {
			circle(x+j*k, y, 1.9*k, col)
		}
	case "star":
		stroke(0, -9, 3, -3, 9, -2, 5, 2, 6, 9, 0, 6, -6, 9, -5, 2, -9, -2, -3, -3, 0, -9)
	case "save":
		stroke(0, -9, 0, 4)
		stroke(-5, -1, 0, 4, 5, -1)
		stroke(-8, 4, -8, 8, 8, 8, 8, 4)
	case "search":
		arc(x-2*k, y-2*k, 6*k, thickness, 0, 360, col)
		stroke(3, 3, 9, 9)
	case "focus":
		stroke(-9, -3, -9, -8, -4, -8)
		stroke(4, -8, 9, -8, 9, -3)
		stroke(-9, 3, -9, 8, -4, 8)
		stroke(4, 8, 9, 8, 9, 3)
		circle(x, y, 2.8*k, col)
	case "eq":
		for j, h := range []float32{3, -4, 1} {
			xx := float32(j-1) * 7
			stroke(xx, -8, xx, h-3)
			stroke(xx, h+3, xx, 8)
			arc(x+xx*k, y+h*k, 2.2*k, thickness, 0, 360, col)
		}
	case "plus":
		stroke(-6, 0, 6, 0)
		stroke(0, -6, 0, 6)
	case "close":
		stroke(-5, -5, 5, 5)
		stroke(5, -5, -5, 5)
	case "min":
		stroke(-6, 0, 6, 0)
	case "max":
		stroke(-5, -5, 5, -5, 5, 5, -5, 5, -5, -5)
	case "list":
		for i := -1; i <= 1; i++ {
			j := float32(i) * 6
			circle(x-9*k, y+j*k, 1.3*k, col)
			stroke(-4, j, 9, j)
		}
	case "left":
		stroke(3, -7, -4, 0, 3, 7)
	case "right":
		stroke(-3, -7, 4, 0, -3, 7)
	case "sound", "mute":
		stroke(-9, -3, -5, -3, 1, -8, 1, 8, -5, 3, -9, 3, -9, -3)
		if id == "sound" {
			arc(x, y, 6.2*k, thickness, -42, 42, col)
			arc(x, y, 10.5*k, thickness, -46, 46, col)
		} else {
			stroke(5, -3, 11, 3)
			stroke(5, 3, 11, -3)
		}
	case "play":
		triangle(x+1*k, y, 19*k, col)
	case "pause":
		for _, p := range []float32{-6.6, 1.8} {
			box(x+p*k, y-9*k, 4.8*k, 18*k, 1.8*k, col)
		}
	case "prev", "next":
		if id == "next" {
			triangle(x-2*k, y, 16*k, col)
			box(x+7*k, y-8.5*k, 3*k, 17*k, 1*k, col)
		} else {
			rl.DrawTriangle(v(x+8*k, y-8.9*k), v(x-6*k, y), v(x+8*k, y+8.9*k), visible(col))
			box(x-10*k, y-8.5*k, 3*k, 17*k, 1*k, col)
		}
	case "shuffle":
		stroke(-10, -6, -6, -6, -3, -3)
		stroke(3, 3, 6, 6, 10, 6)
		stroke(7, 3, 10, 6, 7, 9)
		stroke(-10, 6, -6, 6, 5, -6, 10, -6)
		stroke(7, -9, 10, -6, 7, -3)
	case "repeat", "one":
		stroke(-9, 0, -9, -3, -6, -6, 9, -6, 6, -9)
		stroke(9, -6, 6, -3)
		stroke(9, 0, 9, 3, 6, 6, -9, 6, -6, 9)
		stroke(-9, 6, -6, 3)
		if id == "one" {
			stroke(-1, -1, 1, -2, 1, 2)
		}
	case "linear":
		stroke(-9, -5, 9, -5, 6, -8)
		stroke(9, -5, 6, -2)
		stroke(-9, 5, 9, 5, 6, 2)
		stroke(9, 5, 6, 8)
	case "disc":
		arc(x, y, 8.3*k, thickness, 0, 360, col)
		arc(x, y, 2*k, 1.45*k, 0, 360, col)
		arc(x, y, 5.4*k, 1.3*k, 196, 255, col)
		arc(x, y, 5.4*k, 1.3*k, 16, 75, col)
	case "lyrics":
		stroke(-3, 6, -6, 6, -8, 4, -8, -6, -6, -8, 6, -8, 8, -6, 8, 4, 6, 6, 1, 6)
		stroke(-4, -3, 4, -3)
		stroke(-4, 1, 1, 1)
		stroke(-3, 6, -4, 9, 1, 6)
	}
}
