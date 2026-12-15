package main

import (
	_ "embed"
	"fmt"
	rl "github.com/gen2brain/raylib-go/raylib"
	"math"
	"sort"
	"time"
)

//go:embed shaders/rack.fs
var rackGL string

//go:embed shaders/panel.fs
var panelGL string

func ease(l, h, t float32) float32 { t = clamp((t-l)/(h-l), 0, 1); return t * t * (3 - 2*t) }
func arch(t float32) float32       { return float32(math.Sin(math.Pi * float64(t))) }

type jewel struct {
	idx                                                                         int
	offset, x, y, h, angle, roll, extension, light, opacity, scale, pitch, spin float32
}

// 起步跟手，接近卡位时逐渐增大阻力，拖满一格仍能直接完成。
func dragTravel(delta float32) float32 {
	x := clamp(delta, -1, 1)
	return x * (1 + .28*(1-x*x))
}

func (a *player) rewindSlide(dt float32) {
	// 临界阻尼的解析解在掉帧时也不会越过零点，避免预览反方向的唱片。
	const spring = 26
	fall := float32(math.Exp(-spring * float64(dt)))
	dv := (a.returnSpeed + spring*a.offset) * dt
	a.offset = (a.offset + dv) * fall
	a.returnSpeed = (a.returnSpeed - spring*dv) * fall
	if abs(a.offset) < .0005 {
		a.offset, a.returnSpeed = 0, 0
	}
}

func (a *player) wheelStep(delta float32, now time.Time) int {
	gap := now.Sub(a.lastWheel)
	if gap > 320*time.Millisecond || delta*a.wheelCarry < 0 {
		a.wheelCarry = 0
	}
	a.lastWheel = now
	a.wheelCarry = clamp(a.wheelCarry+delta, -2, 2)
	if abs(a.wheelCarry) < .9999 || now.Sub(a.lastNotch) < 155*time.Millisecond {
		return 0
	}
	dir := 1
	if a.wheelCarry > 0 {
		dir = -1
	}
	a.lastNotch = now
	a.wheelCarry += float32(dir)
	return dir
}

// 拖动时直接预览换片时间线，松手沿同一进度继续播放。
func (a *player) transition() (at, previous, distance int, t, spin, oldSpin float32) {
	if a.offset == 0 || len(a.tracks) < 2 {
		return a.at, a.previous, a.distance, a.reveal, a.rotation, a.previousAngle
	}
	step := 1
	if a.offset > 0 {
		step = -1
	}
	progress := abs(a.offset)
	return wrap(a.at+step, len(a.tracks)), a.at, step, progress, 0, a.rotation
}
func (a *player) finishSlide(delta float32) {
	if len(a.tracks) < 2 {
		return
	}
	if a.offset*delta <= 0 {
		a.offset = clamp(delta, -1, 1)
	}
	next, _, step, t, _, _ := a.transition()
	if a.shuffle {
		a.history = append(a.history, a.at)
		if len(a.history) > 128 {
			a.history = a.history[1:]
		}
	}
	a.manualTrack(next, step, a.playing)
	a.reveal = t
	a.drift = min(3, max(0, -float32(step)*a.velocity)*.62)
	a.velocity = 0
}
func (d *display) layout(a *player) []jewel {
	n := len(a.tracks)
	if n == 0 {
		return nil
	}
	w, h := d.w, d.h
	ly := a.lyricsMode
	jn := a.journey
	sc := mix(min(.527*h, .304*w), min(h*.395, w*.232), ly)
	center := mix(.5, .255, ly) * w
	rackBase := h * .647
	at, prev, step, t, angleNow, oldAngle := a.transition()
	change := prev >= 0 && prev != at
	// 先收起旧唱片，再把选中的封套提过挡杆，向前翻转。
	start := float32(0)
	if change {
		start = .255
	}
	take := ease(start, .725, t)
	settle := arch(ease(.725, .93, t))
	slide := ease(.18, .63, t) + .028*arch(ease(.63, .80, t)) - .006*arch(ease(.80, .94, t))
	shift := float32(step) * (1 - slide)
	if !change {
		shift = 0
	}
	js := d.slots[:0]
	for m := -min(n/2, 6+absInt(step)); m <= min((n-1)/2, 6+absInt(step)); m++ {
		id := wrap(at+m, n)
		o := float32(m) + shift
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
		if dist > 6.65 && id != at && id != prev {
			continue
		}
		lift, ext, spin := float32(0), float32(0), float32(0)
		if id == at {
			lift = take
			ext = (.731*ease(.535, .935, t) + .016*arch(ease(.895, 1, t))) * lift
			spin = angleNow
		} else if id == prev && change {
			lift = 1 - ease(.115, .455, t)
			ext = .731 * (1 - ease(.0, .24, t))
			spin = oldAngle
		}
		if jn == 1 && id != at {
			continue
		}
		if ly > .98 && id != at && id != prev {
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
		if jn > 0 && id == at {
			alpha = 1
		}
		if alpha < .005 {
			continue
		}
		size := mix(min(h*.372, w*.231)*(1-.024*extra), sc, lift)
		spacing := .024 * w
		spread := mix(.169*w, .327*w, take)
		if change {
			spread = mix(.169*w, .327*w, max(take, 1-ease(.14, .43, t)))
		}
		squeeze := arch(min(1, slide)) * ease(.2, 1, dist) * (1 - far)
		spacing *= 1 - .21*squeeze
		x := center + side*(u*spread+extra*spacing)
		x = mix(x, center-.462*size*ext+o*sc*.36, lift)
		y := mix(rackBase-size*.46, h*mix(.391, .367, ly), lift)
		y -= size * (.196*arch(lift) + .102*hit*(1-lift) + .13*hand - .009*settle*lift)
		x += d.k * (a.pan*3 + side*hit*5) * (1 - lift)
		angle := mix(side*ease(0, .32, dist)*(.82+.097*min(extra, 4)-hit*.145)+.11*(1-u), .063+.102*a.pan, lift)
		roll := mix(side*ease(0, .22, dist)*(.034+.013*extra), .021+.024*a.pan-.07*hand, lift) + .09*side*arch(lift)*ease(0, .22, dist)
		pitch := mix(-.15+hit*.082, -.044+a.tilt*.071-.072*hand, lift) + .117*arch(lift)
		brightness := mix(.726-.048*extra-.08*far+.228*hit, 1, lift)
		y += h * .11 * ease(0, .49, jn) * (1 - lift)
		if id == at && jn > 0 {
			alpha = 1
			lift = 1
			brightness = 1
			tr := ease(0, .54, jn)
			sx, sy, sh := float32(.185), float32(.636), float32(.176)
			if a.wideView {
				sx, sy, sh = .302, .688, .136
			}
			x = mix(x, w*sx, tr)
			y = mix(y, h*sy, tr) - .043*h*arch(tr)
			angle = mix(angle, -.14, tr)
			roll = mix(roll, 0, tr)
			pitch = mix(pitch, -.11, tr)
			size = mix(size, min(w*.104, h*sh), tr)
			ext = 0
		}
		if id == at && a.flip > 0 {
			f := ease(0, 1, a.flip)
			angle = mix(angle, 3.14159265, f)
			pitch *= 1 - f
			roll *= 1 - f
			ext *= 1 - ease(0, .37, f)
			x = mix(x, center, ease(0, .46, f))
			y -= size * .075 * arch(f)
		}
		js = append(js, jewel{id, o, x, y, size, angle, roll, ext, brightness, alpha, lift, pitch, spin})
	}
	// 连拖时先从按下瞬间的姿态接手，避免上一张未落稳就瞬移。
	if a.offset != 0 && len(a.held) > 0 {
		blend := ease(0, .16, abs(a.offset))
		for j := range js {
			for _, start := range a.held {
				if start.idx == js[j].idx {
					js[j].blendFrom(start, blend)
					break
				}
			}
		}
	}
	sort.SliceStable(js, func(i, j int) bool { return js[i].scale*20-abs(js[i].offset) < js[j].scale*20-abs(js[j].offset) })
	return js
}
func (j *jewel) blendFrom(p jewel, t float32) {
	j.x = mix(p.x, j.x, t)
	j.y = mix(p.y, j.y, t)
	j.h = mix(p.h, j.h, t)
	j.angle = mix(p.angle, j.angle, t)
	j.pitch = mix(p.pitch, j.pitch, t)
	j.roll = mix(p.roll, j.roll, t)
	j.extension = mix(p.extension, j.extension, t)
	j.scale = mix(p.scale, j.scale, t)
	j.light = mix(p.light, j.light, t)
	j.opacity = mix(p.opacity, j.opacity, t)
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
	_, _, _, progress, _, _ := a.transition()
	sh.params("lighting", float32(a.light), a.elapsed, flag(a.advanced), 0)
	sh.params("solo", 0, a.hover[j.idx], j.scale, arch(ease(.35, .99, progress))*j.scale)
	sh.params("pose", j.angle, j.pitch, j.roll, j.extension)
	sh.params("state", j.spin, j.light, j.opacity, flag(t.tex.ID > 0))
	sh.params("tint", t.tint[0], t.tint[1], t.tint[2], 1/j.h)
	x, y, r, b := float32(-.72), float32(-.69), float32(1.44)+j.extension, float32(1.4)
	sh.params("region", x, y, r, b)
	rl.BeginShaderMode(sh.Shader)
	draw(tex, j.x+x*j.h, j.y+y*j.h, r*j.h, b*j.h, white)
	rl.EndShaderMode()
}

//go:embed assets/cabinet.jpg
var cabinetData []byte

//go:embed assets/guard.png
var guardData []byte

func (d *display) rail(a *player) {
	w, h := d.w, d.h
	fade := (1 - a.lyricsMode) * (1 - ease(.02, .42, a.journey))
	if fade < .003 {
		return
	}
	if d.guard.ID == 0 {
		d.guard = texture(rl.LoadImageFromMemory(".png", guardData, int32(len(guardData))))
	}
	d.glow(w*.125, h*.662, w*.29, h*.065, alpha(rl.Black, .62*fade))
	d.glow(w*.875, h*.662, w*.29, h*.065, alpha(rl.Black, .62*fade))
	sh := d.rack
	sh.params("lighting", float32(a.light), a.pan, flag(a.advanced), fade)
	rl.BeginShaderMode(sh.Shader)
	draw(d.guard, 0, h*(.5+(1-fade)*.095), w, h*198/1080, white)
	rl.EndShaderMode()
	d.text(fmt.Sprintf("%02d    /    %02d", a.at+1, len(a.tracks)), w*.5, h*.731, max(13, 14*d.k), .5, w*.087, 600, 2, alpha(accent, fade))
}

type rackKey struct {
	at, count, revision int
	hue                 [3]float32
}

func (d *display) backdrop(a *player, js []jewel) {
	w, h := d.w, d.h
	sh := d.stage
	if d.cabinet.ID == 0 {
		d.cabinet = texture(rl.LoadImageFromMemory(".jpg", cabinetData, int32(len(cabinetData))))
	}
	sh.params("lighting", float32(a.light), a.pan, a.tilt, flag(a.advanced))
	sh.params("light", a.hue[0], a.hue[1], a.hue[2], a.lyricsMode)
	rl.BeginShaderMode(sh.Shader)
	draw(d.cabinet, 0, 0, w, h, white)
	rl.EndShaderMode()
	if len(js) == 0 {
		return
	}

	for _, j := range js {
		if j.scale > .19 {
			continue
		}
		d.glow(j.x, j.y+j.h*.42, j.h*1.29, j.h*.19, alpha(rl.Black, .82*j.opacity))
		d.glow(j.x+.16*j.h, j.y+.05*j.h, j.h*.79, j.h*1.26, alpha(rl.Black, .62*j.opacity))
		d.sleeve(a, j)
	}
	d.rail(a)
}

// 只有木架完全静止时才复用背景，正面黑胶、控件和波形仍按原分辨率绘制。
func (d *display) room(a *player, js []jewel) {
	w, h := int32(d.w), int32(d.h)
	bg := &d.background
	if bg.ID != 0 && (bg.Texture.Width != w || bg.Texture.Height != h) {
		rl.UnloadRenderTexture(*bg)
		*bg = rl.RenderTexture2D{}
		d.cacheValid = false
	}
	stable := len(js) > 0 && a.journey == 0 && a.lyricsMode == 0 && a.reveal == 1 && a.offset == 0 && a.liftByHand == 0 && a.pan == 0 && a.tilt == 0 && (len(a.hover) == 0 || len(a.hover) == 1 && a.hover[a.at] > 0) && a.hue == a.current().tint
	if !stable || !a.playing || w*h > 3840*2160 {
		d.backdrop(a, js)
		return
	}
	key := rackKey{a.at, len(a.tracks), a.artRevision, a.hue}
	if bg.ID == 0 {
		*bg = rl.LoadRenderTexture(w, h)
		if !rl.IsRenderTextureValid(*bg) {
			rl.UnloadRenderTexture(*bg)
			*bg = rl.RenderTexture2D{}
			d.backdrop(a, js)
			return
		}
	}
	if !d.cacheValid || d.cached != key {
		rl.BeginTextureMode(*bg)
		d.backdrop(a, js)
		rl.EndTextureMode()
		d.cached, d.cacheValid = key, true
	}
	// 背景已合成，直接拷贝颜色，避免半透明阴影二次混合。
	rl.DisableColorBlend()
	rl.DrawTexturePro(bg.Texture, rect(0, 0, d.w, -d.h), rect(0, 0, d.w, d.h), v(0, 0), 0, rl.White)
	rl.DrawRenderBatchActive()
	rl.EnableColorBlend()
}
func (d *display) scene(a *player, js []jewel) {
	w, h, k := d.w, d.h, d.k
	tex := d.textureFor(a.current())
	if a.towardDeck < 1 || a.current() == nil {
		d.room(a, js)
	}
	if a.towardDeck > 0 && a.current() != nil {
		d.dropRack()
		d.drawInterior(a)
		d.drawMonitors(a, false)
	} else {
		d.dropInterior()
	}
	if a.journey == 0 || a.current() == nil {
		d.deck.dropSamples()
	}
	if a.current() == nil {
		d.brand(w/2-51*k, h*.34, k)
		d.label("拖入音乐文件或文件夹", w/2, h*.45, 20*k, white)
		d.text("FLAC     MP3     WAV     OGG", w/2, h*.505, 15*k, .5, 0, 400, 2, sub)
		return
	}
	for j := len(js) - 1; j >= 0; j-- {
		a.request(js[j].idx)
	}
	if a.journey > 0 && a.journey < .19 {
		d.platter(a, tex)
	}
	for _, j := range js {
		if j.scale <= .19 {
			continue
		}
		// 封套提起时投影留在木板上，随高度变宽变淡。
		ground := mix(h*.661, j.y+j.h*.52, max(a.lyricsMode, a.towardDeck))
		rise := clamp((ground-j.y-j.h*.5)/j.h, 0, .48)
		d.glow(j.x+.42*j.extension*j.h, ground, j.h*(1.49+j.extension), j.h*(.13+.48*rise), alpha(rl.Black, (.85-rise)*j.opacity))
		d.glow(j.x+.38*j.h, j.y+.04*j.h, j.h*.71, j.h*1.34, alpha(rl.Black, .53*j.opacity))
		d.glow(j.x, ground-.008*j.h, j.h*1.49, j.h*.039, alpha(rl.Black, (.94-1.8*rise)*j.opacity))
		d.sleeve(a, j)
		if j.idx == a.at && a.flip > .78 {
			d.liner(a, j)
		}
	}

	if a.journey >= .19 {
		d.platter(a, tex)
		d.drawMonitors(a, true)
	}
}
