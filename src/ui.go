package main

import (
	"fmt"
	rl "github.com/gen2brain/raylib-go/raylib"
	"math"
	"time"
)

type input struct {
	volumeTip, right                       bool
	x, y, wheel                            float32
	pressed, down, released, hand, blocked bool
	tip                                    string
	tx, ty                                 float32
}

func poll() *input {
	p := rl.GetMousePosition()
	return &input{right: rl.IsMouseButtonPressed(rl.MouseButtonRight), x: p.X, y: p.Y, wheel: rl.GetMouseWheelMove(), pressed: rl.IsMouseButtonPressed(rl.MouseButtonLeft), down: rl.IsMouseButtonDown(rl.MouseButtonLeft), released: rl.IsMouseButtonReleased(rl.MouseButtonLeft)}
}
func (i *input) over(x, y, w, h float32) bool {
	return !i.blocked && abs(i.x-x) < w/2 && abs(i.y-y) < h/2
}
func (i *input) hit(x, y, w, h float32) bool {
	if i.over(x, y, w, h) {
		i.hand = true
		return true
	}
	return false
}
func (i *input) button(id, tip string, x, y, k float32, col C4) bool {
	hit := i.hit(x, y, 40*k, 40*k)
	if hit {
		circle(x, y, 18*k, alpha(white, .09))
		col = white
		if tip != "" {
			i.tip = tip
			i.tx = x
			i.ty = y - 39*k
		}
	}
	icon(id, x, y, k, col)
	return hit && i.pressed
}
func (d *display) header(a *player, i *input) {
	w, k := d.w, d.k
	y := float32(37) * k
	d.brand(44*k, y, k)
	if i.button("more", "播放设置  Ctrl+,", 172*k, y, k, sub) {
		a.options = true
		i.pressed = false
	}
	x := w / 2
	tw := 97 * k
	x -= tw * .5
	box(x-tw, y-19*k, tw*3, 38*k, 20*k, alpha(white, .045))
	rim(x-tw, y-19*k, tw*3, 38*k, 20*k, alpha(white, .09))
	box(x-tw+3*k+tw*a.lyricsMode, y-16*k, tw-6*k, 32*k, 18*k, alpha(accent, .146))
	for j, s := range []string{"唱片架", "歌词", "沉浸"} {
		cx := x + (float32(j)-.5)*tw
		col := sub
		if j < 2 && (j == 1) == a.showLyrics {
			col = accent
		}
		if i.hit(cx, y, tw, 42*k) {
			col = white
			if i.pressed {
				if j == 2 {
					a.immerse()
					i.pressed = false
				} else {
					a.showLyrics = j == 1
				}
			}
		}
		icon([]string{"disc", "lyrics", "focus"}[j], cx-22*k, y, .88*k, col)
		d.label(s, cx+11*k, y, 14*k, col)
	}
	d.coverActions(a, i, y)
	x = w - 197*k
	hit := i.hit(x, y, 108*k, 40*k)
	box(x-53*k, y-17*k, 106*k, 34*k, 18*k, alpha(white, .045+.09*flag(hit)))
	rim(x-53*k, y-17*k, 106*k, 34*k, 18*k, alpha(white, .16))
	icon("plus", x-32*k, y, k, white)
	d.label("添加音乐", x+10*k, y, 14*k, white)
	if hit && i.pressed {
		a.add(pick())
	}
	for j, id := range []string{"close", "max", "min"} {
		x = w - (29+float32(j)*40)*k
		if i.button(id, "", x, y, .96*k, sub) {
			if j == 0 {
				a.exit = true
			} else {
				winCmd(3 - j)
			}
		}
	}
}
func (d *display) shelf(a *player, i *input, js []jewel, dt float32) {
	w, h, k := d.w, d.h, d.k
	a.hovered = -1
	if a.journey > .1 {
		return
	}
	if a.showLyrics {
		d.lyrics(a, i)
	}
	region := i.over(w*.5, h*.397, w, .548*h) && (!a.showLyrics || i.x < w*.48)
	if region {
		if !a.showLyrics {
			for j, dir := range []int{-1, 1} {
				x := 35 * k
				if j == 1 {
					x = w - x
				}
				y := h * .418
				hot := i.hit(x, y, 48*k, 62*k)
				if len(js) > 1 {
					circle(x, y, 19*k, alpha(dark, .52+.35*flag(hot)))
					arc(x, y, 19*k, 1, 0, 360, alpha(white, .15))
					icon([]string{"left", "right"}[j], x, y, .87*k, white)
					if hot && i.pressed {
						a.step(dir, false)
						return
					}
				}
			}
		}
		for j := len(js) - 1; j >= 0; j-- {
			o := js[j]
			// 把鼠标还原到封套所在的平面，叠放时只响应实际露出的部分。
			u, v := (i.x-o.x)/o.h, (i.y-o.y)/o.h
			sn, cs := math.Sincos(float64(o.roll))
			u, v = u*float32(cs)+v*float32(sn), v*float32(cs)-u*float32(sn)
			sa, ca := math.Sincos(float64(o.angle))
			sb, cb := math.Sincos(float64(o.pitch))
			dx := u*float32(ca) + 4.5*float32(sa)
			dy := v*float32(cb) + float32(sb)*(u*float32(sa)-4.5*float32(ca))
			dz := -v*float32(sb) + float32(cb)*(u*float32(sa)-4.5*float32(ca))
			t := (.018 - 4.5*float32(cb*ca)) / dz
			sx, sy := -4.5*float32(sa)+dx*t, 4.5*float32(sb*ca)+dy*t
			if abs(sx) < .506 && abs(sy) < .506 || o.extension > 0 && (sx-o.extension)*(sx-o.extension)+sy*sy < .24 {
				i.hand = true
				a.hovered = o.idx
				break
			}
		}
		if i.wheel != 0 && a.drag == "" && len(a.tracks) > 1 {
			if dir := a.wheelStep(i.wheel, time.Now()); dir != 0 {
				a.step(dir, false)
				a.drift = 1.8
			}
		}
		if i.pressed && len(js) > 0 {
			a.velocity, a.returnSpeed = 0, 0
			a.drag = "deck"
			a.dragX = i.x
			a.dragY = i.y
			a.liftByHand = 0
			a.dragIndex = a.hovered
			if a.reveal < 1 || a.offset != 0 {
				a.held = append(a.held[:0], js...)
			}
		}
	}
	if a.drag == "deck" {
		delta := i.x - a.dragX
		if i.down {
			a.liftByHand = 0
			if abs(delta) < 72*k && abs(delta) < abs(a.dragY-i.y) {
				a.liftByHand = clamp((a.dragY-i.y)/(h*.18), 0, 1)
			}
			if len(a.tracks) > 1 && abs(delta) > max(4*k, abs(a.dragY-i.y)) {
				next := dragTravel(delta / min(h*.32, 260*k))
				a.velocity = mix(a.velocity, (next-a.offset)/max(.001, dt), 1-float32(math.Exp(-29*float64(dt))))
				a.offset = next
			} else {
				a.offset = 0
			}
		} else {
			a.drag = ""
			if a.liftByHand > .54 && a.dragIndex == a.at && abs(delta) < 72*k {
				a.immerse()
			} else if (abs(delta) > 44*k || abs(delta) > 18*k && a.velocity*delta > 0 && abs(a.velocity) > 1.6) && abs(delta) >= abs(a.dragY-i.y) {
				a.finishSlide(delta / min(h*.32, 260*k))
			} else if abs(delta) > 5*k || abs(i.y-a.dragY) > 5*k {
				return
			} else if a.flipped {
				a.flipped = false
			} else if a.dragIndex == a.at {
				a.toggle()
			} else if a.dragIndex >= 0 {
				step := a.dragIndex - a.at
				if abs(float32(step)) > float32(len(a.tracks))/2 {
					if step > 0 {
						step -= len(a.tracks)
					} else {
						step += len(a.tracks)
					}
				}
				a.manualTrack(a.dragIndex, step, a.playing)
			}
		}
	}
	px, py := float32(0), float32(0)
	if region && a.hovered == a.at {
		px = clamp((i.x-w*mix(.5, .255, a.lyricsMode))/(h*.32), -1, 1)
		py = clamp((i.y-h*mix(.391, .367, a.lyricsMode))/(h*.21), -1, 1)
	}
	a.pan = towards(a.pan, px, dt*8)
	a.tilt = towards(a.tilt, py, dt*8)
}
func (d *display) lyrics(a *player, i *input) {
	k, w, h := d.k, d.w, d.h
	cx, cy := w*.708, h*.367

	if len(a.lines) == 0 {
		d.label("暂无同步歌词", cx, cy-25*k, 19*k, sub)
		hot := i.hit(cx, cy+27*k, 152*k, 38*k)
		box(cx-76*k, cy+8*k, 152*k, 38*k, 19*k, alpha(accent, .84+flag(hot)*.16))
		d.label("查找歌词", cx, cy+27*k, 15*k, dark)
		if hot && i.pressed {
			i.pressed = false
			a.openLyricsPicker()
		}
		return
	}
	d.verses(a, i, cx, cy, w*.46, h*.148, h*.593, .5)
	y := h * .671
	for j, s := range []string{languages[a.language], "−", fmt.Sprintf("%+.1f s", float64(a.delay)/1000), "+", "桌面歌词", "查找歌词"} {
		x := cx + []float32{-177, -118, -63, -8, 61, 165}[j]*k
		width := []float32{74, 36, 72, 36, 92, 92}[j] * k
		hot := i.hit(x, y, width, 36*k)
		col := sub
		if hot || j == 4 && a.desktop || j == 0 || j == 5 {
			col = accent
		}
		if hot || j == 0 || j >= 4 {
			box(x-width/2, y-16*k, width, 32*k, 15*k, alpha(col, .07+.08*flag(hot)))
		}
		d.label(s, x, y, 14*k, col)
		if hot && i.pressed {
			switch j {
			case 0:
				a.language = (a.language + 1) % 3
			case 1:
				a.adjustDelay(-100)
			case 2:
				a.adjustDelay(-a.delay)
			case 3:
				a.adjustDelay(100)
			case 4:
				a.desktop = !a.desktop
			case 5:
				i.pressed = false
				a.openLyricsPicker()
			}
		}
	}
}
func (d *display) meta(a *player) {
	t := a.current()
	if t == nil {
		return
	}
	w, h, k := d.w, d.h, d.k
	left := w * .041
	fade := ease(0, .28, a.reveal)
	rise := (1 - fade) * 9 * k
	d.text(t.title, left, h*.833+rise, 28*k, 0, w*.238, 700, 0, alpha(white, fade))
	d.text(t.artist, left, h*.885+rise, 16*k, 0, w*.235, 400, 0, alpha(sub, fade))
	if !a.showLyrics && len(a.lines) > 0 {
		idx := a.line()
		if pos, _ := a.position(); pos >= a.lineTime(idx) {
			main, _ := a.lines[idx].pair(a.language)
			d.text(main, w-35*k, h*.831, 16.5*k, 1, w*.244, 500, 0, alpha(accent, fade))
		}
	}
}
func (d *display) wave(a *player, i *input) {
	w, h, k := d.w, d.h, d.k
	cw := min(w*.432-134*k, k*620)
	y := h * .822
	if a.focus {
		cw = min(w*.554, k*750)
		y = h * .846
	}
	left := w*.5 - cw*.5
	right := left + cw
	timeNow, dur := a.position()
	v := float32(timeNow / max(.01, dur))
	over := i.hit(w*.5, y, cw+8, 44*k)
	if over && i.pressed {
		a.drag = "wave"
	}
	if a.drag == "wave" {
		v = clamp((i.x-left)/cw, 0, 1)
		timeNow = float64(v) * dur
		if !i.down {
			a.seek(timeNow)
			a.drag = ""
		}
	}
	d.text(clock(timeNow), left-12*k, y, 14.5*k, 1, 0, 400, 2, white)
	d.text(clock(dur), right+12*k, y, 14.5*k, 0, 0, 400, 2, sub)
	count := int(cw / (4 * k))
	for j := 0; j < count; j++ {
		p := float32(j) / float32(count-1)
		mag := a.peaks.vals[int(p*(bins-1))]
		bh := max(3*k, mag*26*k)
		col := alpha(sub, .35+.18*mag)
		if p < v {
			col = accent
		}
		box(left+p*cw-k, y-bh/2, 2.28*k, bh, 1.1*k, col)
	}
	x := left + cw*v
	d.glow(x, y, 38*k, 66*k, alpha(accent, .36))
	box(x-1.25*k, y-22*k, 2.5*k, 44*k, 1.25*k, white)
	if over {
		sec := dur * float64(clamp((i.x-left)/cw, 0, 1))
		i.tip = clock(sec) + "    右键识别本曲片段"
		if i.right && a.drag == "" {
			a.askRecognition(sec)
			i.tip = ""
		}
		i.tx = i.x
		i.ty = y - 36*k
		line(i.x, y-18*k, i.x, y+18*k, 1, alpha(white, .6))
	}
}
func (d *display) controls(a *player, i *input) {
	w, h, k := d.w, d.h, d.k
	cx, y := w/2, h*.906
	if a.focus {
		y = h * .93
	}
	id := "play"
	if a.playing {
		id = "pause"
	}
	hot := i.hit(cx, y, 68*k, 68*k)
	a.playHot = hot
	if hot && i.pressed {
		a.playPress = 1
	}
	r := (30 + 2*a.playHover - 2*a.playPress) * k
	d.glow(cx, y, 160*k, 139*k, alpha(accent, .22+.17*a.playHover))
	circle(cx, y, r, accent)
	arc(cx, y, r-.8*k, 1.2*k, 190, 338, alpha(white, .67))
	arc(cx, y, r+4*k, 1, 0, 360, alpha(accent, .32))
	icon(id, cx, y, 1.07*k, dark)
	if hot && i.pressed {
		a.toggle()
	}
	if i.button("prev", "上一首", cx-82*k, y, 1.1*k, white) {
		a.step(-1, false)
	}
	if i.button("next", "下一首", cx+82*k, y, 1.1*k, white) {
		a.step(1, false)
	}
	shuffle := sub
	if a.shuffle {
		shuffle = accent
		circle(cx-150*k, y+17*k, 2*k, accent)
	}
	if i.button("shuffle", "随机播放", cx-150*k, y, k, shuffle) {
		a.shuffle = !a.shuffle
		a.history = nil
		if a.shuffle && a.mode == 2 {
			a.mode = 0
		}
	}
	mode := []string{"列表循环", "顺序播放", "单曲循环"}
	if i.button([]string{"repeat", "linear", "one"}[a.mode], mode[a.mode], cx+150*k, y, k, sub) {
		a.mode = (a.mode + 1) % 3
		if a.mode == 2 {
			a.shuffle = false
		}
		a.notice(mode[a.mode])
	}
	if t := a.current(); t != nil {
		x := w * .041
		y := h * .943
		if a.focus {
			y = h * .93
		}
		box(x, y-11*k, 49*k, 22*k, 5*k, alpha(accent, .11))
		rim(x, y-11*k, 49*k, 22*k, 5*k, alpha(accent, .31))
		d.text(t.format, x+24.5*k, y, 12*k, .5, 0, 600, 1, accent)
		if a.song != nil {
			rate := fmt.Sprintf("%g kHz", float64(a.song.rate)/1000)
			if a.song.depth > 0 {
				rate = fmt.Sprintf("%d bit   %s", a.song.depth, rate)
			}
			d.text(rate, x+56*k, y, 14*k, 0, w*.24-54*k, 400, 2, sub)
		}
	}
	eqColor := sub
	if a.eq.on {
		eqColor = accent
	}
	ex := w - 254*k
	if i.button("eq", "调音  E", ex, y, k, eqColor) {
		a.openEQ()
		i.pressed = false
	}
	d.label("调音", ex+30*k, y, 13*k, eqColor)
	if i.hit(ex+33*k, y, 36*k, 34*k) && i.pressed {
		a.openEQ()
		i.pressed = false
	}
	x := w - 185*k
	left := x + 24*k
	cw := 76 * k
	hotVolume := i.hit(x+42*k, y, 124*k, 40*k)
	if hotVolume && i.wheel != 0 && a.drag == "" {
		a.nudgeVolume(i.wheel)
	}
	if i.over(left+cw/2, y, cw+8*k, 36*k) && i.pressed {
		a.drag = "vol"
	}
	dragging := a.drag == "vol"
	if dragging {
		a.setVol((i.x - left) / cw)
		if !i.down {
			a.drag = ""
		}
	}
	if i.over(x, y, 40*k, 40*k) && i.pressed {
		a.mute()
		a.volumeUntil = time.Now().Add(time.Second)
	}
	vol := a.audibleVolume()
	id = "sound"
	if vol == 0 {
		id = "mute"
	}
	i.button(id, "", x, y, k, sub)
	if !i.blocked && (hotVolume || dragging || (i.tip == "" && time.Now().Before(a.volumeUntil))) {
		i.tip = fmt.Sprintf("%.0f%%", vol*100)
		if a.muted {
			i.tip = "静音  0%"
		}
		i.tx = left + cw*vol
		i.ty = y - 26*k
		i.volumeTip = true
	}
	box(left, y-1.6*k, cw, 3.2*k, 2*k, alpha(white, .22))
	if vol > 0 {
		box(left, y-1.6*k, cw*vol, 3.2*k, 2*k, white)
	}
	circle(left+cw*vol, y, 4.3*k, white)
	if i.button("list", "播放列表", w-42*k, y, 1.1*k, sub) {
		a.openList()
		i.pressed = false
	}
}
func (d *display) queue(a *player, i *input) {
	k, w, h := d.k, d.w, d.h
	pw := min(w*.47, 391*k)
	x := w - pw*a.drawer
	box(0, 0, w, h, 0, alpha(rl.Black, .48*a.drawer))
	box(x, 0, pw, h, 0, C4{R: 24, G: 23, B: 25, A: 255})
	line(x, 0, x, h, 1, alpha(white, .12))
	ids := a.filtered()
	label := fmt.Sprintf("全部   %d", len(ids))
	if len(a.queue) > 0 && !a.starred && !a.searching {
		label = fmt.Sprintf("队列 %d   ·   全部 %d", len(a.queue), len(ids))
	}
	if a.starred {
		label = fmt.Sprintf("收藏   %d", len(ids))
	}
	if a.searching {
		label = a.query + "│"
		if a.query == "" {
			label = "歌名、歌手、专辑  │"
		}
	}
	d.text(label, x+21*k, 42*k, 16*k, 0, pw-179*k, 600, 0, white)
	if i.hit(x+90*k, 42*k, 155*k, 38*k) && i.pressed {
		a.find()
	}
	if i.button("search", "搜索  Ctrl+F", x+pw-151*k, 42*k, k, sub) {
		a.find()
	}
	col := sub
	if a.starred {
		col = accent
	}
	if i.button("star", "只看收藏", x+pw-112*k, 42*k, k, col) {
		a.starred = !a.starred
		a.dirty = true
		a.scroll = 0
	}
	if i.button("save", "导出当前列表", x+pw-73*k, 42*k, k, sub) && len(ids) > 0 {
		if path := exportPath(); path != "" {
			if exportList(path, a.tracks, ids) != nil {
				a.notice("无法写入 M3U8")
			} else {
				a.notice("已保存播放列表")
			}
		}
	}
	if len(ids) == 0 {
		msg := "没有匹配的音乐"
		if a.indexing {
			msg = "正在读取专辑信息"
		}
		d.label(msg, x+pw/2, h*.42, 16*k, sub)
	}
	if i.button("close", "", x+pw-35*k, 42*k, k, white) || i.x < x && i.pressed {
		a.list = false
		return
	}
	row := 68 * k
	visible := max(1, int((h-88*k)/row))
	a.scroll = min(max(0, len(ids)-visible), max(0, a.scroll-int(math.Round(float64(i.wheel)))))
	for z := 0; z < visible && a.scroll+z < len(ids); z++ {
		j := ids[a.scroll+z]
		t := a.tracks[j]
		a.request(j)
		y := 107*k + row*float32(z)
		star := alpha(sub, .5)
		if t.favorite {
			star = accent
		}
		if i.button("star", "收藏", x+pw-35*k, y, .86*k, star) {
			a.favorite(t)
			return
		}
		hit := i.hit(x+pw/2-22*k, y, pw-72*k, row-3*k)
		if hit || j == a.at {
			box(x+14*k, y-row/2+2*k, pw-28*k, row-4*k, 10*k, alpha(accent, .09+.05*flag(hit)))
		}
		if hit && i.pressed {
			a.playResult(ids, j)
		}
		col := white
		if j == a.at {
			col = accent
		}
		if t.tex.ID != 0 {
			draw(t.tex, x+27*k, y-22*k, 44*k, 44*k, white)
		} else {
			icon("disc", x+49*k, y, 1.4*k, sub)
		}
		d.text(t.title, x+85*k, y-11*k, 15*k, 0, pw-154*k, 600, 0, col)
		d.text(t.artist, x+85*k, y+12*k, 13*k, 0, pw-153*k, 400, 0, sub)

	}
	if len(ids) > visible {
		height := h - 90*k
		unit := height / float32(len(ids))
		box(w-6, 75*k+float32(a.scroll)*unit, 3, unit*float32(visible), 2, alpha(white, .32))
	}
}
func (d *display) render(a *player, i *input, dt float32) {
	a.frame++
	if a.mini {
		d.miniView(a, i, dt)
		return
	}
	if a.focus {
		d.fitMonitors(a)
	}
	js := d.layout(a)
	rl.BeginDrawing()
	rl.ClearBackground(dark)
	quiet := a.focus && a.chrome == 0
	if quiet != rl.IsCursorHidden() {
		if quiet {
			rl.HideCursor()
		} else {
			rl.ShowCursor()
		}
	}
	modal := a.identify != nil || a.findArt != nil || a.findLyrics != nil || a.chooser != nil || a.updates.visible
	original := i
	if modal {
		i = &input{x: i.x, y: i.y}
	}
	i.blocked = modal || a.options || quiet || a.list || a.tuning || a.drawer > .01
	d.scene(a, js)
	if a.focus {
		visibility = ease(.23, .69, a.journey)
		d.focusView(a, i)
		visibility = a.chrome
		if visibility > 0 {
			d.cinemaHeader(a, i)
		}
	} else {
		d.header(a, i)
		visibility = 1 - ease(.05, .48, a.journey)
		d.shelf(a, i, js, dt)
		d.meta(a)
		visibility = 1
	}
	if visibility > 0 {
		d.wave(a, i)
		d.controls(a, i)
	}
	visibility = 1
	if a.drawer > .01 && !a.options {
		i.blocked = !a.list
		d.queue(a, i)
	}
	if (a.tuning || a.console > 0) && !a.options {
		i.blocked = !a.tuning
		d.equalizer(a, i)
	}
	if a.options {
		i.blocked = false
		d.preferences(a, i)
	}
	if a.chooser != nil {
		i = original
		i.blocked = false
		d.wallPanel(a, i)
	}
	if a.updates.visible {
		i = original
		i.blocked = false
		d.updatePanel(a, i)
	}
	if a.findArt != nil {
		i = original
		i.blocked = false
		d.coverPanel(a, i)
	}
	if a.findLyrics != nil {
		i = original
		i.blocked = false
		d.lyricsPanel(a, i)
	}
	if a.identify != nil {
		i = original
		i.blocked = false
		d.recognitionPanel(a, i)
	}
	if time.Now().Before(a.until) && !i.volumeTip && a.identify == nil && a.findArt == nil && a.findLyrics == nil && a.chooser == nil && !a.updates.visible {
		i.tip = a.message
		i.tx = d.w / 2
		i.ty = 95 * d.k
	}
	if i.tip != "" && !quiet {
		sz := 13 * d.k
		if i.volumeTip {
			sz = 15 * d.k
		}
		tw := d.text(i.tip, 0, 0, sz, .5, 0, 400, 0, rl.Blank) + 24*d.k
		box(i.tx-tw/2, i.ty-14*d.k, tw, 28*d.k, 10*d.k, alpha(dark, .97))
		rim(i.tx-tw/2, i.ty-14*d.k, tw, 28*d.k, 10*d.k, alpha(white, .15))
		if i.volumeTip {
			d.text(i.tip, i.tx, i.ty, sz, .5, 0, 600, 0, accent)
		} else {
			d.label(i.tip, i.tx, i.ty, sz, white)
		}
	}
	if i.hand != a.mouse {
		if i.hand {
			rl.SetMouseCursor(int32(rl.MouseCursorPointingHand))
		} else {
			rl.SetMouseCursor(int32(rl.MouseCursorDefault))
		}
		a.mouse = i.hand
	}
	rl.EndDrawing()
}
