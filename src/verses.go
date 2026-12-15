package main

import (
	"fmt"
	rl "github.com/gen2brain/raylib-go/raylib"
	"strings"
)

var languages = [...]string{"双语", "原文", "译文"}

func (l lyric) pair(mode int) (string, string) {
	if l.translation == "" || mode == 1 {
		return l.text, ""
	}
	tr := strings.ReplaceAll(l.translation, "\n", "  ·  ")
	if mode == 2 {
		return tr, ""
	}
	return l.text, tr
}
func (a *player) adjustDelay(ms int) {
	a.delay = min(30000, max(-30000, a.delay+ms))
	a.notice(fmt.Sprintf("歌词延时  %+.1f 秒", float64(a.delay)/1000))
}
func (d *display) verses(a *player, i *input, x, base, width, top, bottom, align float32) {
	idx := a.line()
	k := d.k
	pos, _ := a.position()
	pos -= float64(a.delay) / 1000
	spacing := min(68*k, d.h*.081)
	if a.focus {
		spacing = min(57*k, d.h*.066)
	}
	for j := max(0, idx-5); j < min(len(a.lines), idx+6); j++ {
		off := float32(j) - a.row
		y := base + spacing*off
		if y < top || y > bottom {
			continue
		}
		active := j == idx
		weight := 400
		font := (17 + 3*flag(a.focus)) * k
		c := alpha(white, max(.1, .71-.173*abs(off)))
		if active {
			weight = 700
			font = (23 + 4*flag(a.focus)) * k
			c = white
			if a.focus && align == 0 {
				box(x-20*k, y-11*k, 2.2*k, 22*k, k, accent)
				d.glow(x-19*k, y, 19*k, 89*k, alpha(accent, .4))
			}
		}
		if a.focus && !active {
			font = 15 * k
			c = alpha(white, .74)
		}
		if i.hit(x+width*(.5-align), y, width, spacing-1) {
			c = accent
			if i.pressed {
				a.seek(a.lineTime(j))
			}
		}
		l := a.lines[j]
		main, tr := l.pair(a.language)
		if tr != "" && (!a.focus || active) {
			y -= 11 * k
			d.text(tr, x, y+font*.56+11*k, 14*k, align, width, 400, 0, alpha(sub, float32(c.A)/255*.92))
		}
		measure := func(s string) float32 { return d.text(s, 0, 0, font, 0, 0, weight, 0, rl.Blank) }
		if active && measure(main) > width {
			font = max(16*k, font*width/measure(main))
		}
		w := d.text(main, x, y, font, align, width, weight, 0, c)
		if !active || len(l.words) == 0 || main != l.text || pos < l.words[0].at {
			continue
		}
		var cut float32
		for n, m := range l.words {
			if pos < m.at {
				break
			}
			if n+1 < len(l.words) && pos >= l.words[n+1].at {
				continue
			}
			start := measure(m.prefix)
			end := w
			stop := m.at + .5
			if n+1 < len(l.words) {
				end = measure(l.words[n+1].prefix)
				stop = l.words[n+1].at
			} else if j+1 < len(a.lines) {
				stop = min(a.lines[j+1].sec, m.at+1)
			}
			cut = mix(start, end, clamp(float32((pos-m.at)/max(.001, stop-m.at)), 0, 1))
		}
		rl.BeginScissorMode(int32(x-align*w), 0, int32(min(w, cut)), int32(d.h))
		d.text(main, x, y, font, align, width, weight, 0, accent)
		rl.EndScissorMode()
	}
}
