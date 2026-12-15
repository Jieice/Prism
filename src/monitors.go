package main

/*
#include "native.h"
*/
import "C"
import (
	_ "embed"
	"fmt"
	rl "github.com/gen2brain/raylib-go/raylib"
	"math"
)

//go:embed shaders/monitor.fs
var monitorGL string

type monitor struct{ x, depth float32 }

func (a *player) cancelDrag() {
	if a.drag == "speaker" {
		a.monitors[a.dragIndex] = a.heldMonitor
		a.applyMonitors()
	}
	a.drag = ""
}
func (a *player) setWide(wide bool) { a.cancelDrag(); a.wideView = wide }
func (a *player) monitorSpan() float32 {
	if a.wideView {
		return .347
	}
	return .424
}
func (a *player) resetMonitors() {
	a.monitors = [2]monitor{{-1, 0}, {1, 0}}
	a.applyMonitors()
}
func (a *player) matrix() [4]float32 {
	if !a.focus {
		return [4]float32{1, 0, 0, 1}
	}
	var m [4]float32
	group := min(abs(a.monitors[0].x), abs(a.monitors[1].x))
	if a.monitors[0].x*a.monitors[1].x <= 0 {
		group = 0
	} else if a.drag != "speaker" {
		group = 1
	}
	for j, s := range a.monitors {
		x := clamp(s.x, -1, 1)
		x = mix(x, float32(math.Copysign(1, float64(x))), ease(.12, .55, group))
		level := 1 + .25*s.depth
		m[j] = (1 - x) * .5 * level
		m[j+2] = (1 + x) * .5 * level
	}
	// 两只箱子挪到同侧时等比收低，保留声像和满幅余量。
	norm := max(1, m[0]+m[1], m[2]+m[3])
	for j := range m {
		m[j] /= norm
	}
	return m
}
func (a *player) applyMonitors() {
	m := a.matrix()
	C.speakerMix(C.float(m[0]), C.float(m[1]), C.float(m[2]), C.float(m[3]))
}
func (d *display) monitorLayout(a *player, s monitor) (x, y, h float32) {
	base, size := float32(.719), float32(.30)
	if a.wideView {
		base, size = .743, .235
	}
	// 两只音箱并排时也能放进唱机与屏幕边缘之间。
	_, _, deck := d.discSize(a)
	span := a.monitorSpan() * d.w
	h = min(size*d.h*(1+.165*s.depth), (.5*d.w-span)*3.16, (span-.79*deck)*1.06)
	return (.5 + s.x*a.monitorSpan()) * d.w, (base + s.depth*.078) * d.h, h
}

// 在唱机两侧找连续空位，封套边缘与底座和箱体均留出间隙。
func (d *display) sleeveSpot(a *player) (float32, float32) {
	_, _, deck := d.discSize(a)
	maxSize := min(.104*d.w, mix(.176, .136, flag(a.wideView))*d.h)
	gap := max(5*d.k, .018*deck)
	bestX, bestSize := float32(0), float32(0)
	for _, side := range []float32{-1, 1} {
		from := .79 * deck
		for j := 0; j < 3; j++ {
			end, next := d.w*.5, d.w*.5
			for id, s := range a.monitors {
				if a.drag == "speaker" && a.dragIndex == id {
					s = a.heldMonitor
				}
				x, _, h := d.monitorLayout(a, s)
				u := (x - d.w*.5) * side
				if u+.30*h > from && u-.30*h < end {
					end = u - .30*h
					next = u + .30*h
				}
			}
			size := min(maxSize, (end-from-2*gap)/1.06)
			if size > bestSize {
				bestSize = size
				bestX = d.w*.5 + side*(from+gap+.53*size)
			}
			if next >= d.w*.5 {
				break
			}
			from = next
		}
		if bestSize >= .72*maxSize {
			break
		}
	}
	return bestX, bestSize
}

// 切换场景或改变窗口大小后，按新桌面宽度重新约束落点。
func (d *display) fitMonitors(a *player) {
	if a.drag == "speaker" {
		return
	}
	before := a.monitors
	span := d.w * a.monitorSpan()
	_, _, deck := d.discSize(a)
	var radius [2]float32
	for j, s := range before {
		_, _, h := d.monitorLayout(a, s)
		radius[j] = .30 * h / span
		u := clamp(abs(s.x), .79*deck/span+radius[j], 1)
		a.monitors[j].x = float32(math.Copysign(float64(u), float64(s.x)))
	}
	if before[0].x*before[1].x > 0 {
		near, far := 0, 1
		if abs(before[0].x) > abs(before[1].x) {
			near, far = 1, 0
		}
		sign := float32(math.Copysign(1, float64(before[0].x)))
		sep := radius[0] + radius[1]
		u, v := abs(a.monitors[near].x), abs(a.monitors[far].x)
		if v-u < sep {
			u = min(u, 1-sep)
			a.monitors[near].x = sign * u
			a.monitors[far].x = sign * (u + sep)
		}
	}
	if a.monitors != before {
		a.applyMonitors()
	}
}
func (d *display) drawMonitors(a *player, held bool) {
	fade := ease(.33, .85, a.journey)
	if fade == 0 {
		return
	}
	for j, s := range a.monitors {
		if (a.drag == "speaker" && a.dragIndex == j) != held {
			continue
		}
		x, y, h := d.monitorLayout(a, s)
		lift := flag(held)
		d.glow(x+.044*h, y-.025*h, h*1.23, h*(.18+.1*lift), alpha(rl.Black, .9*fade))
		d.glow(x, y-.009*h, .81*h, .058*h, alpha(rl.Black, (.9-.47*lift)*fade))
		y -= lift * .043 * h
		sh := d.monitorShader
		sh.params("box", s.x, s.depth, float32(j), fade)
		pulse := mix(a.meters[0], a.meters[1], (s.x+1)/2) * a.audibleVolume()
		sh.params("beam", float32(a.light), flag(a.advanced), lift, pulse)
		rl.BeginShaderMode(sh.Shader)
		draw(d.white, x-.43*h, y-h, .86*h, h, white)
		rl.EndShaderMode()
		if a.chrome > 0 || held {
			d.text([]string{"L", "R"}[j], x, y-.068*h, 12*d.k, .5, 0, 600, 2, alpha(accent, fade*max(a.chrome, lift)))
		}
	}
}
func (d *display) interact(a *player, i *input) bool {
	if i.blocked || a.journey < .98 {
		return false
	}
	k := d.k
	if a.drag == "speaker" {
		j := a.dragIndex
		s := a.heldMonitor
		s.x = clamp(s.x+(i.x-a.dragX)/(d.w*a.monitorSpan()), -1, 1)
		s.depth = clamp(s.depth+(i.y-a.dragY)/(d.h*.078), -1, 1)
		other := a.monitors[1-j]
		_, _, oh := d.monitorLayout(a, other)
		span := d.w * a.monitorSpan()
		// 只有对准箱体中心才交换，其余落点贴近可用边缘。
		swap := abs(s.x-other.x)*span < .16*oh && abs(s.depth-other.depth)*.078*d.h < .18*oh
		if swap {
			i.tip = "松手对调左右音箱"
			i.tx = clamp(i.x, 110*k, d.w-110*k)
			i.ty = i.y - 45*k
		} else {
			i.tip = "松手放置"
			i.tx = clamp(i.x, 80*k, d.w-80*k)
			i.ty = i.y - 45*k
		}
		if !i.down {
			if swap {
				s = other
				a.monitors[1-j] = a.heldMonitor
				a.notice("两只音箱已对调")
			} else if s.x == 0 {
				s.x = float32(math.Copysign(.001, float64(a.heldMonitor.x)))
			}
			a.drag = ""
			i.tip = ""
		}
		a.monitors[j] = s
		d.fitMonitors(a)
		a.applyMonitors()
		i.hand = true
		i.pressed = false
		return true
	}
	if a.drag == "" {
		for j, s := range a.monitors {
			x, y, h := d.monitorLayout(a, s)
			if !i.hit(x, y-h*.5, h*.56, h) {
				continue
			}
			i.tip = "拖动音箱改变声场，拖到另一只上方对调"
			i.tx = clamp(x, 160*k, d.w-160*k)
			i.ty = y - h - 23*k
			if i.right {
				a.resetMonitors()
			}
			if i.pressed {
				a.drag = "speaker"
				a.dragIndex = j
				a.dragX = i.x
				a.dragY = i.y
				a.heldMonitor = s
				i.pressed = false
			}
			return true
		}
	}
	cx, cy, size := d.discSize(a)
	// 与顶点着色器共用唱机平面的透视投影。
	project := func(x, y float32) (float32, float32) {
		t := size * 4.5 / (4.5 - y*float32(math.Sin(1.07)))
		return cx + x*t, cy + y*t*float32(math.Cos(1.07))
	}
	for j, x := range []float32{-.505, .512, .656} {
		xx, yy := project(x, .445)
		hot := i.hit(xx, yy, .13*size, .101*size)
		if a.drag == "" && !hot || a.drag != "" && (a.drag != "knob" || a.dragIndex != j) {
			continue
		}
		i.tx = xx
		i.ty = yy - .12*size
		i.hand = true
		if j == 0 {
			i.tip = "播放或暂停"
			if i.pressed {
				a.toggle()
			}
			i.pressed = false
			return true
		}
		val := a.audibleVolume()
		if j == 1 {
			val = (a.balance + 1) / 2
		}
		if i.pressed {
			a.drag = "knob"
			a.dragIndex = j
			a.dragY = i.y
			a.knobStart = val
			i.pressed = false
		}
		if a.drag == "knob" || i.wheel != 0 || i.right {
			if a.drag == "knob" {
				val = a.knobStart + (a.dragY-i.y)/(145*k)
				if !i.down {
					a.drag = ""
				}
			}
			val = clamp(val+i.wheel*.02, 0, 1)
			if j == 1 {
				if i.right {
					val = .5
				}
				a.balance = 2*val - 1
				balance(a.balance)
			} else if i.right {
				a.mute()
			} else {
				a.setVol(val)
			}
		}
		if j == 1 {
			i.tip = fmt.Sprintf("声道平衡  %+.0f   右键居中", a.balance*100)
		} else {
			i.tip = fmt.Sprintf("音量  %.0f%%   右键静音", a.audibleVolume()*100)
		}
		return true
	}
	x, y := project(.704, .06)
	if (i.hit(x, y, .086*size, .26*size) && a.drag == "") || a.drag == "fader" {
		if i.pressed {
			a.drag = "fader"
			i.pressed = false
		}
		pos, dur := a.position()
		if a.drag == "fader" {
			// 用推子表面的高度反投影，拖动时只预览，松手后跳转一次。
			v := (i.y - cy) / size
			sn, cs := float32(math.Sin(1.07)), float32(math.Cos(1.07))
			trackY := (v*(4.5+.022*cs) - 4.5*.022*sn) / (4.5*cs + v*sn)
			a.scrub = clamp((trackY+.199)/.44, 0, 1)
			pos = dur * float64(a.scrub)
			if !i.down {
				a.seek(pos)
				a.drag = ""
			}
		}
		i.tip = "滑动定位   " + clock(pos)
		i.tx = x
		i.ty = y - .21*size
		return true
	}
	return false
}
