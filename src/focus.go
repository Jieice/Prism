package main

import (
	rl "github.com/gen2brain/raylib-go/raylib"
	"math"
	"time"
)

func (a *player) immerse() {
	a.options = false
	a.flipped = false
	a.focus = !a.focus
	a.applyMonitors()
	a.list, a.tuning = false, false
	a.drawer = 0
	a.cancelDrag()
	a.activity = time.Now()
	a.chrome = 1
	cinema(a.focus)
}
func (a *player) back() {
	switch {
	case a.mini:
		a.miniMode()
	case a.options:
		a.options = false
	case a.tuning:
		a.tuning = false
	case a.list:
		a.list = false
	case a.flipped:
		a.flipped = false
	case a.focus:
		a.immerse()
	default:
		a.showLyrics = false
	}
	a.cancelDrag()
}
func (a *player) openList() {
	a.options = false
	a.searching = false
	a.query = ""
	a.starred = false
	a.dirty = true
	a.list = !a.list
	a.tuning = false
	a.scroll = max(0, a.at-2)
	a.cancelDrag()
}
func (a *player) openEQ() {
	a.options = false
	a.tuning = !a.tuning
	if a.tuning {
		a.meters = [2]float32{}
	}
	a.list = false
	a.drawer = 0
	a.cancelDrag()
}
func (d *display) discSize(a *player) (float32, float32, float32) {
	if a.wideView {
		s := min(d.w*.278, d.h*.387)
		return d.w*.5 - .098*s, d.h * .622, s
	}
	s := min(d.w*.402, d.h*.573)
	return d.w*.5 - .098*s, d.h * .511, s
}
func (d *display) platter(a *player, tex rl.Texture2D) {
	cx, cy, size := d.discSize(a)
	t := a.current()
	jn := a.journey
	lift := ease(.225, .755, jn)
	settle := ease(.60, .88, jn) * ease(.26, .76, a.reveal)
	appear := ease(.13, .52, jn)
	if appear > 0 {
		cy += size * .32 * (1 - appear)
		d.glow(cx+.094*size, cy+size*.44, size*2.22, size*.44, alpha(rl.Black, .95*appear))
		d.glow(cx+.09*size, cy+.31*size, size*2.55, size*1.38, alpha(rl.Black, .62*appear))
		// 两个前脚在固定视角下的投影，阴影与底座一起入场。
		for _, foot := range []float32{-.524, .699} {
			d.glow(cx+foot*size, cy+.492*size, .33*size, .084*size, alpha(rl.Black, .97*appear))
		}
	}
	pitch, yaw, roll := float32(1.07), float32(0), float32(0)
	if appear > 0 {
		d.drawDeck(a, cx, cy, size, pitch, yaw, roll, appear, max(a.lift, 1-settle), ease(.91, 1, settle))
	}
	if settle < 1 {
		fly := 1 - ease(.29, .72, a.reveal)
		start := mix(min(d.h*.527, d.w*.304), min(d.h*.395, d.w*.232), a.lyricsMode)
		x := mix(d.w*mix(.5, .255, a.lyricsMode)+start*.383, cx, lift) + size*(.145*arch(lift)-.16*fly)
		y := mix(d.h*mix(.391, .367, a.lyricsMode), cy, lift) - size*(.227*arch(lift)+.23*(1-settle)*lift+.13*fly)
		scale := mix(start, size, lift) * (1 + .092*arch(lift) + .04*fly)
		sh := d.jewel
		sh.params("lighting", float32(a.light), a.elapsed, 0, 0)
		sh.params("solo", 2, 0, 0, 0)
		sh.params("pose", mix(.063, yaw, lift), mix(-.044, pitch, lift), mix(.021, roll, lift), 0)
		sh.params("state", a.rotation, 1, 1-ease(.91, 1, settle), flag(t.tex.ID > 0))
		sh.params("tint", t.tint[0], t.tint[1], t.tint[2], 1/scale)
		sh.params("region", -.84, -.79, 1.87, 1.69)
		rl.BeginShaderMode(sh.Shader)
		draw(tex, x-.84*scale, y-.79*scale, 1.87*scale, 1.69*scale, white)
		rl.EndShaderMode()
	}
}
func (d *display) focusView(a *player, i *input) {
	a.pan, a.tilt = 0, 0
	t := a.current()
	if t == nil {
		return
	}
	cx, cy, size := d.discSize(a)
	if d.interact(a, i) {
		i.blocked = true
	}
	if math.Hypot(float64(i.x-cx), float64(i.y-cy-.022*size)/.485) < float64(size*.50) && !i.blocked {
		i.hand = true
		if i.pressed {
			a.toggle()
		}
	}
	k, w, h := d.k, d.w, d.h
	x := w * .5
	// 字幕留在窗景上方，给转盘、唱臂和底部波形让出空间。
	base := h * .164
	headline := t.title + "    ·    " + t.artist
	if len(a.lines) == 0 {
		d.text(t.title, x, base-21*k, 27*k, .5, w*.6, 700, 0, white)
		d.text(t.artist, x, base+17*k, 16*k, .5, w*.6, 400, 0, accent)
		return
	}
	d.text(headline, x, base-47*k, 15*k, .5, w*.52, 600, 0, accent)
	d.verses(a, i, x, base, w*.72, base-30*k, base+min(78*k, h*.085)+4*k, .5)
}
func (d *display) cinemaHeader(a *player, i *input) {
	k := d.k
	d.brand(44*k, 39*k, k)
	if i.button("more", "聆听设置  Ctrl+,", 172*k, 39*k, k, white) {
		a.options = true
		i.pressed = false
	}
	for j, b := range []string{map[bool]string{true: "房间  W", false: "全景  W"}[a.wideView], "选壁纸", map[bool]string{true: "高级  G", false: "轻量  G"}[a.advanced], "音箱复位"} {
		bx := (244 + float32(j)*92) * k
		hot := i.hit(bx, 39*k, 86*k, 36*k)
		box(bx-42*k, 22*k, 84*k, 34*k, 16*k, alpha(dark, .56+.28*flag(hot)))
		d.label(b, bx, 39*k, 14*k, accent)
		if hot && i.pressed {
			i.pressed = false
			switch j {
			case 0:
				a.setWide(!a.wideView)
			case 1:
				a.browseWallpaper()
			case 2:
				a.advanced = !a.advanced
				a.artRevision++
			case 3:
				a.resetMonitors()
				a.notice("音箱已复位，恢复原始立体声")
			}
		}
	}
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
