package main

import (
	"fmt"
	rl "github.com/gen2brain/raylib-go/raylib"

	"math"
)

type bands [6]float32
type equalizer struct {
	on    bool
	gains bands
}

var frequencies = [6]float64{60, 160, 400, 1000, 3000, 10000}
var profiles = []struct {
	name  string
	gains bands
}{
	{"原声", bands{}},
	{"桌面音箱", bands{0, -2, 0, 0, 1.5, 0}},
	{"暖声", bands{2, 1.5, .5, 0, -1, -1.5}},
	{"人声", bands{-1.5, -1, 0, 1.5, 2, .5}},
	{"耳机", bands{1, 1, 0, 0, -2, 0}},
	{"低音", bands{4, 2, -.5, -1, .5, .5}},
	{"通透", bands{.5, -1, -1.5, .5, 1, 2.5}},
}

type bank struct {
	filter [6][5]float64
	n      int
	trim   float64
}

func (b *bank) response(f float64, rate int) float64 {
	w := 2 * math.Pi * f / float64(rate)
	sn, cs := math.Sincos(w)
	cs2, sn2 := 2*cs*cs-1, 2*cs*sn
	power := func(u, v, t float64) float64 { r := u + v*cs + t*cs2; i := v*sn + t*sn2; return r*r + i*i }
	mag := 1.
	for _, c := range b.filter[:b.n] {
		mag *= power(c[0], c[1], c[2]) / power(1, c[3], c[4])
	}
	return 10 * math.Log10(mag)
}
func (eq equalizer) design(rate int) bank {
	b := bank{trim: 1}
	if !eq.on {
		return b
	}
	// 采用 miniaudio 的峰值滤波公式，参数计算放在界面线程完成。
	for j, g := range eq.gains {
		f := frequencies[j]
		if g == 0 || f >= float64(rate)*.49 {
			continue
		}
		s, c := math.Sincos(2 * math.Pi * f / float64(rate))
		a := s / (2 * .96)
		A := math.Pow(10, float64(g)/40)
		norm := 1 + a/A
		b.filter[b.n] = [5]float64{(1 + a*A) / norm, -2 * c / norm, (1 - a*A) / norm, -2 * c / norm, (1 - a/A) / norm}
		b.n++
	}
	if b.n == 0 {
		return b
	}
	peak := 0.
	for f := 20.; f < math.Min(float64(rate)/2, 24000); f *= 1.019 {
		peak = max(peak, b.response(f, rate))
	}
	b.trim = math.Pow(10, -(peak+.5)/20)
	return b
}
func (a *player) applyEQ() {
	if a.song == nil {
		return
	}
	b := a.eq.design(a.song.rate)
	sendEQ(&b, a.song.rate, !a.playing)
}
func (d *display) equalizer(a *player, i *input) {
	k := min(d.k, d.h/631)
	w, h := 710*k, 564*k
	f := ease(0, 1, a.console)
	x, y := (d.w-w)/2, (d.h-h)/2+40*k*(1-f)
	if a.tuning && i.pressed && !i.over(x+w/2, y+h/2, w, h) {
		a.back()
		return
	}
	visibility = f
	defer func() { visibility = 1 }()
	box(0, 0, d.w, d.h, 0, alpha(rl.Black, .57))
	d.glow(x+w/2, y+h*.76, w*1.75, h*1.47, alpha(rl.Black, .92))
	shader := d.panel
	shader.params("detail", 0, w, h, f)
	rl.BeginShaderMode(shader.Shader)
	draw(d.white, x, y, w, h, white)
	rl.EndShaderMode()
	X := func(v float32) float32 { return x + v*k }
	Y := func(v float32) float32 { return y + v*k }
	icon("eq", X(42), Y(40), 1.14*k, accent)
	d.text("调音台", X(66), Y(40), 20*k, 0, 0, 600, 0, white)
	d.text("S T E R E O", X(149), Y(42), 12*k, 0, 0, 500, 2, alpha(accent, .75))
	for channel, level := range a.meters {
		d.meter(X(316+float32(channel)*121), Y(56), k, level, []string{"L", "R"}[channel])
	}
	if i.button("close", "", X(673), Y(40), k, sub) {
		a.back()
		return
	}
	change := false
	if i.hit(X(578), Y(40), 123*k, 39*k) && i.pressed {
		if a.eq.gains == (bands{}) {
			a.eq.gains = profiles[2].gains
		}
		a.eq.on = !a.eq.on
		change = true
	}
	status := "原声"
	switchCol := alpha(white, .17)
	knobCol := white
	if a.eq.on {
		status = "已启用"
		switchCol = accent
		knobCol = dark
	}
	d.text(status, X(579), Y(40), 14*k, 1, 0, 400, 0, sub)
	box(X(592), Y(30), 38*k, 20*k, 10*k, switchCol)
	circle(X(602+18*flag(a.eq.on)), Y(40), 7.5*k, knobCol)
	for j, profile := range profiles {
		xx := X(79 + 92*float32(j))
		yy := Y(96)
		hot := i.hit(xx, yy, 89*k, 40*k)
		if hot && i.pressed {
			if j == 0 {
				a.eq.on = false
			} else {
				a.eq = equalizer{true, profile.gains}
			}
			change = true
		}
		on := (!a.eq.on && j == 0) || (a.eq.on && a.eq.gains == profile.gains)
		col := sub
		if hot {
			col = white
		}
		if on {
			col = accent
		}
		if hot || on {
			box(xx-43*k, yy-17*k, 86*k, 34*k, 9*k, alpha(col, .105))
			rim(xx-43*k, yy-17*k, 86*k, 34*k, 9*k, alpha(col, .218))
		}
		d.label(profile.name, xx, yy, 14.5*k, col)
	}
	rate := 44100
	if a.song != nil {
		rate = a.song.rate
	}
	for j, g := range a.eq.gains {
		xx, yy := X(90+float32(j)*106), Y(345)
		enabled := frequencies[j] < float64(rate)*.49
		hot := enabled && i.hit(xx, yy, 95*k, 135*k)
		if hot && i.pressed {
			a.drag = "gain"
			a.dragIndex = j
			a.dragY = i.y
			a.startDB = g
		}
		drag := a.drag == "gain" && a.dragIndex == j
		if drag || hot && i.wheel != 0 {
			if drag {
				g = a.startDB + float32(math.Round(float64((a.dragY-i.y)/(6*k))))*.5
				if !i.down {
					a.drag = ""
				}
			} else {
				g += .5 * i.wheel
			}
			g = clamp(g, -6, 6)
			a.eq.gains[j] = g
			a.eq.on = a.eq.gains != (bands{})
			change = true
		}
		tone := sub
		if a.eq.on {
			tone = accent
		}
		if hot || drag {
			tone = white
			d.glow(xx, yy, 148*k, 160*k, alpha(accent, .14))
		}
		if !enabled {
			tone = alpha(sub, .28)
		}
		angle := 270 + a.shownGain[j]*21
		for step := -12; step <= 12; step++ {
			phi := (270 + float64(step)*10.5) * math.Pi / 180
			u, v := float32(math.Cos(phi)), float32(math.Sin(phi))
			length := float32(3)
			if step%4 == 0 {
				length = 6
			}
			shade := alpha(white, .29)
			if step == 0 {
				shade = tone
			}
			line(xx+u*42*k, yy+v*42*k, xx+u*(42+length)*k, yy+v*(42+length)*k, 1.1*k, shade)
		}
		circle(xx, yy+3*k, 36*k, alpha(rl.Black, .85))
		arc(xx, yy, 37.5*k, 1.4*k, 144, 396, alpha(white, .14))
		if abs(angle-270) > .1 {
			arc(xx, yy, 37.5*k, 2.4*k, min(angle, 270), max(angle, 270), tone)
		}
		shader.params("detail", 1, angle*math.Pi/180, 0, f)
		rl.BeginShaderMode(shader.Shader)
		draw(d.white, xx-33*k, yy-33*k, 66*k, 66*k, white)
		rl.EndShaderMode()
		d.text([]string{"60 Hz", "160 Hz", "400 Hz", "1 kHz", "3 kHz", "10 kHz"}[j], xx, Y(400), 15*k, .5, 0, 600, 2, white)
		val := fmt.Sprintf("%+.1f dB", g)
		if g == 0 {
			val = "0 dB"
		}
		if !enabled {
			val = "不可用"
		}
		d.text(val, xx, Y(424), 13*k, .5, 0, 500, 2, tone)
	}
	if change {
		a.applyEQ()
	}
	b := a.eq.design(rate)
	d.curve(x, y, k, a, rate)
	line(X(33), Y(448), X(677), Y(448), 1, alpha(white, .135))
	desc := "上下拖动旋钮，滚轮微调"
	if a.eq.on {
		desc = fmt.Sprintf("自动预留 %.1f dB    ·    峰值保护", -20*math.Log10(b.trim))
	}
	circle(X(42), Y(475), 3*k, accent)
	d.glow(X(42), Y(475), 29*k, 29*k, alpha(accent, .43))
	d.text(desc, X(56), Y(475), 13*k, 0, 0, 400, 0, sub)
	if i.hit(X(644), Y(475), 78*k, 38*k) && i.pressed {
		a.eq = equalizer{}
		a.applyEQ()
	}
	d.label("重置", X(644), Y(475), 14*k, accent)
	line(X(33), Y(498), X(677), Y(498), 1, alpha(white, .13))
	button := func(x, width float32, name, tip string, on bool) bool {
		cx, cy := X(x), Y(528)
		hot := i.hit(cx, cy, width*k, 39*k)
		tone := sub
		if on {
			tone = accent
		}
		if hot {
			tone = white
			i.tip, i.tx, i.ty = tip, cx, cy-37*k
		}
		box(cx-width*k/2, cy-17*k, width*k, 34*k, 9*k, alpha(tone, .058+.08*flag(on || hot)))
		rim(cx-width*k/2, cy-17*k, width*k, 34*k, 9*k, alpha(tone, .12+.13*flag(on)))
		d.text(name, cx, cy, 14*k, .5, width*k-12*k, 500, 0, tone)
		return hot && i.pressed
	}
	name := a.output.name
	if name == "" {
		name = "系统默认"
	}
	tip := name + "，点击切换设备"
	if a.playing && a.exclusive {
		tip = fmt.Sprintf("独占输出 %g kHz，点击切换设备", float64(streamRate())/1000)
	}
	if button(162, 258, "输出   "+name, tip, a.output.id != "") {
		devices := outputs()
		next := 0
		for j, dev := range devices {
			if a.output.id == dev.id {
				next = (j + 1) % len(devices)
				break
			}
		}
		a.switchOutput(devices[next], a.exclusive)
	}
	mode := "共享输出"
	if a.exclusive {
		mode = "独占输出"
	}
	if button(377, 145, mode, "独占可能影响其他程序发声，暂停时释放", a.exclusive) {
		a.switchOutput(a.output, !a.exclusive)
	}
	level := "响度均衡   关"
	if a.normalize {
		level = "响度均衡   开"
		if t := a.current(); t != nil {
			if !t.measured {
				level = "响度分析中"
			} else {
				level = fmt.Sprintf("响度均衡   %.1f dB", 20*math.Log10(float64(attenuation(t.loudness))))
			}
		}
	}
	if button(570, 214, level, "只衰减高于 −14 LUFS 的曲目", a.normalize) {
		a.normalize = !a.normalize
		a.applyLevel()
		if a.normalize {
			a.prepareView()
		}
	}
}
func (d *display) curve(x, y, k float32, a *player, rate int) {
	x += 33 * k
	y += 132 * k
	w, h := 644*k, 138*k
	box(x, y, w, h, 12*k, C4{R: 13, G: 16, B: 18, A: 244})
	rim(x, y, w, h, 12*k, alpha(white, .105))
	left := x + 55*k
	right := x + w - 22*k
	mid := y + h/2
	for j := -1; j <= 1; j++ {
		yy := mid + float32(j)*45*k
		d.text([]string{"+6", "0", "−6"}[j+1], x+39*k, yy, 12*k, 1, 0, 400, 2, alpha(sub, .83))
		line(left, yy, right, yy, 1, alpha(white, .082+.138*flag(j == 0)))
	}
	for j := range 13 {
		xx := mix(left, right, float32(j)/12)
		line(xx, y+13*k, xx, y+h-13*k, 1, alpha(white, .073))
	}
	b := equalizer{a.eq.on, a.shownGain}.design(rate)
	hi := math.Min(float64(rate)*.485, 20000.)
	scale := math.Log(hi / 28)
	curve := func(f float64) float32 { return mid - clamp(float32(b.response(f, rate)), -7.5, 7.5)*7.5*k }
	last := curve(28)
	for j := 1; j <= 192; j++ {
		p := float32(j) / 192
		xx := mix(left, right, p)
		yy := curve(28 * math.Exp(scale*float64(p)))
		step := (right - left) / 192
		line(xx, yy, xx, mid, step+.1, alpha(accent, .135))
		line(xx-step, last, xx, yy, 6*k, alpha(accent, .084))
		line(xx-step, last, xx, yy, 1.8*k, accent)
		last = yy
	}
	for _, freq := range frequencies {
		if freq > hi {
			continue
		}
		xx := mix(left, right, float32(math.Log(freq/28)/scale))
		yy := curve(freq)
		d.glow(xx, yy, 35*k, 35*k, alpha(accent, .32))
		circle(xx, yy, 4*k, accent)
		circle(xx, yy, 2*k, dark)
	}
}

func (d *display) meter(x, y, k, level float32, label string) {
	for j := 0; j <= 20; j++ {
		phi := (218 + 104*float64(j)/20) * math.Pi / 180
		u, v := float32(math.Cos(phi)), float32(math.Sin(phi))
		shade := alpha(accent, .65)
		if j > 16 {
			shade = C4{R: 226, G: 118, B: 73, A: 255}
		}
		length := float32(3)
		if j%5 == 0 {
			length = 6
		}
		line(x+u*39*k, y+v*39*k, x+u*(39+length)*k, y+v*(39+length)*k, 1.3*k, shade)
	}
	phi := (218 + 104*float64(level)) * math.Pi / 180
	line(x, y, x+float32(math.Cos(phi))*38*k, y+float32(math.Sin(phi))*38*k, 1.8*k, white)
	circle(x, y, 4*k, accent)
	d.text(label, x+44*k, y-6*k, 13*k, .5, 0, 500, 2, sub)
}
