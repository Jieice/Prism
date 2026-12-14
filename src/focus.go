package main

import (
	"fmt"
	rl "github.com/gen2brain/raylib-go/raylib"
	"math"
	"time"
)

func (a *player) immerse() {
	a.focus = !a.focus
	a.list, a.tuning = false, false
	a.drawer = 0
	a.drag = ""
	a.activity = time.Now()
	a.chrome = 1
	cinema(a.focus)
}
func (a *player) back() {
	switch {
	case a.tuning:
		a.tuning = false
	case a.list:
		a.list = false
	case a.focus:
		a.immerse()
	default:
		a.showLyrics = false
	}
	a.drag = ""
}
func (a *player) openList() {
	a.list = !a.list
	a.tuning = false
	a.scroll = max(0, a.at-2)
	a.drag = ""
}
func (a *player) openEQ() {
	a.tuning = !a.tuning
	if a.tuning {
		a.meters = [2]float32{}
	}
	a.list = false
	a.drawer = 0
	a.drag = ""
}
func (a *player) still() float32 { return 1 - a.chrome*a.chrome*(3-2*a.chrome) }
func (d *display) discSize(a *player) (float32, float32, float32) {
	s := min(d.w*.33, d.h*(.483+.073*a.still()))
	return d.w * .254, d.h * (.548 + .05*a.still()), s
}
func (d *display) platter(a *player, tex rl.Texture2D) {
	cx, cy, size := d.discSize(a)
	pos, dur := a.position()
	t := a.current()
	jn := a.journey
	lift := ease(.225, .755, jn)
	settle := ease(.60, .88, jn) * ease(.26, .76, a.reveal)
	appear := ease(.13, .52, jn)
	if appear > 0 {
		cy += size * .32 * (1 - appear)
		d.glow(cx+.05*size, cy+size*.48, size*2.28, size*.57, alpha(rl.Black, .94*appear))
		d.glow(cx+.02*size, cy+.32*size, size*2.52, size*1.7, alpha(rl.Black, .64*appear))
		d.glow(cx, cy+size*.5, size*1.48, size*.19, alpha(accent, .1*appear))
	}
	sh := d.jewel
	paint := func(kind, x, y, s, pitch, angle, roll, opacity float32) {
		sh.params("solo", kind, float32(pos/max(.01, dur)), max(a.lift, 1-settle), ease(.91, 1, settle))
		sh.params("pose", angle, pitch, roll, 0)
		sh.params("state", a.rotation, 1, opacity, flag(t.tex.ID > 0))
		sh.params("tint", t.tint[0], t.tint[1], t.tint[2], 1/s)
		sh.params("region", -.84, -.79, 1.87, 1.69)
		rl.BeginShaderMode(sh.Shader)
		draw(tex, x-.84*s, y-.79*s, 1.87*s, 1.69*s, white)
		rl.EndShaderMode()
	}
	pitch := .855 + .042*a.tilt
	yaw := -.125 + .045*a.pan
	roll := -.082 + .021*a.pan
	if appear > 0 {
		paint(1, cx, cy, size, pitch, yaw, roll, appear)
	}
	if settle < 1 {
		fly := 1 - ease(.29, .72, a.reveal)
		start := mix(min(d.h*.527, d.w*.304), min(d.h*.395, d.w*.232), a.lyricsMode)
		x := mix(d.w*mix(.5, .255, a.lyricsMode)+start*.383, cx, lift) + size*(.145*arch(lift)-.16*fly)
		y := mix(d.h*mix(.391, .367, a.lyricsMode), cy, lift) - size*(.227*arch(lift)+.23*(1-settle)*lift+.13*fly)
		scale := mix(start, size, lift) * (1 + .092*arch(lift) + .04*fly)
		paint(2, x, y, scale, mix(-.044, pitch, lift), mix(.063, yaw, lift), mix(.021, roll, lift), 1-ease(.91, 1, settle))
	}
}
func (d *display) focusView(a *player, i *input) {
	a.pan = towards(a.pan, clamp(i.x/d.w*2-1, -1, 1), .09)
	a.tilt = towards(a.tilt, clamp(i.y/d.h*2-1, -1, 1), .09)
	t := a.current()
	if t == nil {
		return
	}
	cx, cy, size := d.discSize(a)
	if math.Hypot(float64(i.x-cx), float64(i.y-cy)) < float64(size*.505) && !i.blocked {
		i.hand = true
		if i.pressed {
			a.toggle()
		}
	}
	k, w, h := d.k, d.w, d.h
	x := w * .565
	maxW := w * .393
	drift := h * .053 * a.still()
	y := h*.191 + drift
	if len(a.lines) == 0 {
		y = h*.346 + drift
	}
	d.text(fmt.Sprintf("%02d    /    %02d      ·      %s", a.at+1, len(a.tracks), t.format), x, y-54*k, 12*k, 0, maxW, 500, 2, alpha(accent, .84))
	d.text(t.title, x, y-10*k, 32*k, 0, maxW, 700, 0, white)
	d.text(t.artist, x, y+26*k, 16*k, 0, maxW, 400, 0, alpha(white, .73))
	x = w * .565
	line(x, y+58*k, x+w*.34, y+58*k, 1, alpha(white, .12))
	line(x, y+58*k, x+44*k, y+58*k, 1.5*k, accent)
	if len(a.lines) == 0 {

		pos, dur := a.position()
		d.text(clock(pos)+"    /    "+clock(dur), x, y+106*k, 21*k, 0, 0, 400, 2, white)
		return
	}
	idx := a.line()
	spacing := min(h*.072, 64*k)
	base := h*.518 + drift
	for j := max(0, idx-4); j < min(len(a.lines), idx+5); j++ {
		off := float32(j) - a.row
		py := base + spacing*off
		if py < y+79*k || py > h*.745+drift {
			continue
		}
		col := alpha(white, max(.07, .69-.177*abs(off)))
		weight := 400
		font := 20 * k
		if j == idx {
			weight = 700
			font = 28 * k
			col = C4{R: 255, G: 237, B: 212, A: 255}
			box(x-20*k, py-11*k, 2.2*k, 22*k, k, accent)
			d.glow(x-19*k, py, 19*k, 89*k, alpha(accent, .4))
		}
		if i.hit(x+w*.19, py, w*.40, spacing-.5) {
			col = accent
			if i.pressed {
				a.seek(a.lines[j].sec)
			}
		}
		s := a.lines[j].text
		if j == idx {
			measure := d.text(s, 0, 0, font, 0, 0, weight, 0, rl.Blank)
			if measure > w*.404 {
				font = max(18*k, font*w*.4/measure)
			}
		}
		d.text(s, x, py, font, 0, w*.404, weight, 0, col)
	}
}
func (d *display) cinemaHeader(a *player, i *input) {
	k := d.k
	d.brand(44*k, 39*k, k)
	x, y := d.w-96*k, 39*k
	hit := i.hit(x, y, 140*k, 42*k)
	box(x-69*k, y-18*k, 138*k, 36*k, 20*k, alpha(white, .045+.09*flag(hit)))
	rim(x-69*k, y-18*k, 138*k, 36*k, 20*k, alpha(white, .19))
	icon("left", x-49*k, y, .77*k, white)
	d.label("退出沉浸", x-7*k, y, 14*k, white)
	d.text("Esc", x+43*k, y, 13*k, .5, 0, 400, 2, sub)
	if hit && i.pressed {
		a.immerse()
	}
}
