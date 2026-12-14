package main

import (
	_ "embed"
	"fmt"
	rl "github.com/gen2brain/raylib-go/raylib"
	"math"
	"sort"
)

//go:embed rack.fs
var rackGL string

//go:embed panel.fs
var panelGL string

func ease(l, h, t float32) float32 { t = clamp((t-l)/(h-l), 0, 1); return t * t * (3 - 2*t) }
func arch(t float32) float32       { return float32(math.Sin(math.Pi * float64(t))) }

type jewel struct {
	idx                                                                         int
	offset, x, y, h, angle, roll, extension, light, opacity, scale, pitch, spin float32
}

func (d *display) layout(a *player) []jewel {
	n := len(a.tracks)
	if n == 0 {
		return nil
	}
	w, h := d.w, d.h
	ly := a.lyricsMode
	jn := a.journey
	sc := mix(min(.416*h, .252*w), min(h*.395, w*.232), ly)
	center := mix(.5, .255, ly) * w
	rackBase := h * .551
	t := a.reveal
	change := a.previous >= 0 && a.previous != a.at
	// 先收起旧唱片，再把选中的封套提过挡杆，向前翻转。
	start := float32(0)
	if change {
		start = .29
	}
	take := ease(start, .755, t)
	slide := ease(.20, .63, t)
	shift := float32(a.distance) * (1 - slide)
	if !change {
		shift = 0
	}
	var js []jewel
	for m := -min(n/2, 6+absInt(a.distance)); m <= min((n-1)/2, 6+absInt(a.distance)); m++ {
		id := wrap(a.at+m, n)
		o := float32(m) + shift + a.offset
		if o > float32(n)/2 {
			o -= float32(n)
		} else if o < -float32(n)/2 {
			o += float32(n)
		}
		side := float32(1)
		if o < 0 {
			side = -1
		}
		dist := abs(o)
		if dist > 6.65 && id != a.at && id != a.previous {
			continue
		}
		lift, ext, spin := float32(0), float32(0), float32(0)
		if id == a.at {
			lift = take * (1 - ease(.03, .86, abs(a.offset)))
			ext = .731 * ease(.605, .985, t) * lift
			spin = a.rotation
		} else if id == a.previous && change {
			lift = 1 - ease(.115, .455, t)
			ext = .731 * (1 - ease(.0, .24, t))
			spin = a.previousAngle
		}
		if jn == 1 && id != a.at {
			continue
		}
		if ly > .98 && id != a.at && id != a.previous {
			continue
		}
		hit := a.hover[id]
		hand := float32(0)
		if id == a.dragIndex {
			hand = a.liftByHand
		}
		u := min(dist, 1)
		extra := max(0, dist-1)
		far := ease(3.7, 6.1, dist)
		alpha := (1 - ease(4.33, 5.52, dist)) * (1 - ly*(1-lift)) * (1 - ease(.025, .385, jn)*(1-lift))
		if jn > 0 && id == a.at {
			alpha = 1
		}
		if alpha < .005 {
			continue
		}
		size := mix(min(h*.318, w*.203)*(1-.024*extra), sc, lift)
		spacing := .026 * w
		spread := mix(.166*w, .292*w, take)
		if change {
			spread = mix(.166*w, .292*w, max(take, 1-ease(.14, .43, t)))
		}
		x := center + side*(u*spread+extra*spacing)
		x = mix(x, center-.462*size*ext+o*sc*.36, lift)
		y := mix(rackBase-size*.46, h*mix(.329, .367, ly), lift)
		y -= size * (.168*arch(lift) + .066*hit*(1-lift) + .14*hand)
		x += d.k * (a.pan*3 + side*hit*5) * (1 - lift)
		angle := mix(side*ease(0, .32, dist)*(.88+.095*min(extra, 4))+.11*(1-u), .105+.129*a.pan, lift)
		roll := mix(side*ease(0, .22, dist)*(.034+.013*extra), -.033+.019*a.pan, lift) + .09*side*arch(lift)*ease(0, .22, dist)
		pitch := mix(-.15, -.044+a.tilt*.071, lift)
		brightness := mix(.84-.065*extra-.08*far+.13*hit, 1, lift)
		y += h * .11 * ease(0, .49, jn) * (1 - lift)
		if id == a.at && jn > 0 {
			alpha = 1
			lift = 1
			brightness = 1
			tr := ease(0, .54, jn)
			x = mix(x, w*.165, tr)
			y = mix(y, h*(.264+.043*a.still()), tr) - .043*h*arch(tr)
			angle = mix(angle, -.29, tr)
			roll = mix(roll, -.12, tr)
			pitch = mix(pitch, -.11, tr)
			size = mix(size, min(w*.184, h*.308), tr)
			ext = 0
		}
		js = append(js, jewel{id, o, x, y, size, angle, roll, ext, brightness, alpha, lift, pitch, spin})
	}
	sort.SliceStable(js, func(i, j int) bool { return js[i].scale*20-abs(js[i].offset) < js[j].scale*20-abs(js[j].offset) })
	return js
}
func absInt(x int) int {
	if x < 0 {
		return -x
	}
	return x
}
func (d *display) textureFor(t *track) rl.Texture2D {
	if t != nil && t.tex.ID != 0 {
		return t.tex
	}
	return d.white
}
func (d *display) sleeve(a *player, j jewel) {
	t := a.tracks[j.idx]
	tex := d.textureFor(t)
	sh := d.jewel
	sh.params("solo", 0, 0, j.scale, 0)
	sh.params("pose", j.angle, j.pitch, j.roll, j.extension)
	sh.params("state", j.spin, j.light, j.opacity, flag(t.tex.ID > 0))
	sh.params("tint", t.tint[0], t.tint[1], t.tint[2], 1/j.h)
	x, y, r, b := float32(-.72), float32(-.69), float32(1.44)+j.extension, float32(1.4)
	sh.params("region", x, y, r, b)
	rl.BeginShaderMode(sh.Shader)
	draw(tex, j.x+x*j.h, j.y+y*j.h, r*j.h, b*j.h, white)
	rl.EndShaderMode()
}
func (d *display) rail(a *player, front bool) {
	w, h := d.w, d.h
	fade := (1 - a.lyricsMode) * (1 - ease(.02, .42, a.journey))
	if fade < .003 {
		return
	}
	sh := d.rack
	sh.params("dims", w, h, flag(front), fade)
	sh.params("tone", a.hue[0], a.hue[1], a.hue[2], a.elapsed)
	rl.BeginShaderMode(sh.Shader)
	draw(d.white, 0, h*(.185+(1-fade)*.095), w, h*.488, white)
	rl.EndShaderMode()
	if front {
		k := min(d.k, h/800)
		d.text(fmt.Sprintf("%02d    /    %02d", a.at+1, len(a.tracks)), w*.5, h*(.575+(1-fade)*.095), 12.5*k, .5, 0, 600, 2, alpha(accent, fade))
	}
}
func (d *display) scene(a *player, js []jewel) {
	w, h, k := d.w, d.h, d.k
	sh := d.stage
	tex := d.textureFor(a.current())
	sh.params("screen", mix(.5, .26, max(a.lyricsMode, a.towardDeck)), .366, w/h, .213)
	sh.params("light", a.hue[0], a.hue[1], a.hue[2], 1)
	sh.params("mood", a.elapsed, a.towardDeck, flag(tex.ID != d.white.ID), max(0, float32(tex.Mipmaps)-3.45))
	rl.BeginShaderMode(sh.Shader)
	draw(tex, 0, 0, w, h, white)
	rl.EndShaderMode()
	if a.current() == nil {
		d.brand(w/2-51*k, h*.34, k)
		d.label("拖入音乐文件或文件夹", w/2, h*.45, 20*k, white)
		d.text("FLAC     MP3     WAV     OGG", w/2, h*.505, 15*k, .5, 0, 400, 2, sub)
		return
	}
	for j := len(js) - 1; j >= 0; j-- {
		a.request(js[j].idx)
	}
	d.rail(a, false)
	for _, j := range js {
		if j.scale > .19 {
			continue
		}
		d.glow(j.x, j.y+j.h*.39, j.h*.97, j.h*.28, alpha(rl.Black, .82*j.opacity))
		d.sleeve(a, j)
	}
	d.rail(a, true)
	if a.journey > 0 && a.journey < .19 {
		d.platter(a, tex)
	}
	for _, j := range js {
		if j.scale <= .19 {
			continue
		}
		d.glow(j.x+.21*j.extension*j.h, j.y+j.h*.521, j.h*(1.6+j.extension), j.h*.158, alpha(rl.Black, .83*j.opacity))
		d.glow(j.x, j.y+j.h*.498, j.h*1.49, j.h*.039, alpha(rl.Black, .94*j.opacity))
		d.sleeve(a, j)
	}

	if a.journey >= .19 {
		d.platter(a, tex)
	}
}
