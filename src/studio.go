package main

import (
	"fmt"
	rl "github.com/gen2brain/raylib-go/raylib"
	"time"
)

var scenes = [...]string{"外滩夜雨", "山野晴昼", "湖畔落日"}

func (a *player) setScene(n int) { a.light = n; a.wallpaper = ""; a.artRevision++ }
func (a *player) find() {
	if !a.list {
		a.openList()
	}
	a.searching = true
	a.scroll = 0
	a.dirty = true
}
func (a *player) flipSleeve() {
	if a.focus {
		a.immerse()
	}
	a.showLyrics = false
	a.options = false
	a.flipped = !a.flipped
}
func (d *display) preferences(a *player, i *input) {
	k := min(d.k, d.h/640)
	w, h := 540*k, 606*k
	x, y := (d.w-w)/2, (d.h-h)/2
	box(0, 0, d.w, d.h, 0, alpha(rl.Black, .6))
	d.glow(d.w/2, d.h/2, w*2, h*2, alpha(rl.Black, .8))
	box(x, y, w, h, 22*k, C4{R: 31, G: 28, B: 28, A: 255})
	rim(x, y, w, h, 22*k, alpha(accent, .22))
	if i.pressed && !i.over(d.w/2, d.h/2, w, h) || i.button("close", "", x+w-35*k, y+37*k, k, sub) {
		a.options = false
		return
	}
	d.text("聆听设置", x+32*k, y+39*k, 22*k, 0, 0, 700, 0, white)
	btn := func(u, v, b float32, s string, on bool) bool {
		cx, cy := x+u*k, y+v*k
		hot := i.hit(cx, cy, b*k, 36*k)
		c := sub
		if on || hot {
			c = accent
		}
		box(cx-b*k/2, cy-17*k, b*k, 34*k, 11*k, alpha(c, .05+.08*flag(on || hot)))
		d.label(s, cx, cy, 14*k, c)
		return hot && i.pressed
	}
	d.text(appVersion, x+176*k, y+39*k, 14*k, 0, 112*k, 500, 0, sub)
	if btn(396, 39, 135, "检查更新", false) {
		i.pressed = false
		a.updates.show()
		return
	}
	for j, s := range []string{"迷你唱机  P", "桌面歌词  D", "收进托盘  T"} {
		if btn(108+162*float32(j), 96, 148, s, j == 1 && a.desktop) {
			switch j {
			case 0:
				a.miniMode()
			case 1:
				a.desktop = !a.desktop
			case 2:
				a.hideTray()
			}
			return
		}
	}
	for j, s := range []string{"窗景与光线", "歌词显示", "定时暂停", "记住上次播放", "画质与反馈"} {
		yy := y + (158+59*float32(j))*k
		d.text(s, x+33*k, yy, 15*k, 0, 0, 500, 0, white)
		line(x+32*k, yy+29*k, x+w-32*k, yy+29*k, 1, alpha(white, .08))
	}
	for j, s := range scenes {
		u := 212 + 118*float32(j)
		if btn(u, 158, 106, s, j == a.light && a.wallpaper == "") {
			a.setScene(j)
		}
		if btn(u, 217, 106, languages[j], j == a.language) {
			a.language = j
		}
	}
	for j, n := range []int{0, 15, 30, 60, 90} {
		s := fmt.Sprint(n, " 分")
		if n == 0 {
			s = "关闭"
		}
		if btn(189+71*float32(j), 276, 64, s, n == a.minutes) {
			a.setTimer(n)
		}
	}
	if !a.deadline.IsZero() {
		d.text(clock(max(0, time.Until(a.deadline).Seconds())), x+32*k, y+295*k, 12*k, 0, 0, 400, 2, accent)
	}
	if btn(206, 394, 92, "轻量", !a.advanced) {
		a.advanced = false
		a.artRevision++
	}
	if btn(308, 394, 92, "高级", a.advanced) {
		a.advanced = true
		a.artRevision++
	}
	sound := "换片音  开"
	if a.quietRack {
		sound = "换片音  关"
	}
	if btn(438, 394, 134, sound, !a.quietRack) {
		a.quietRack = !a.quietRack
		if a.quietRack {
			a.stopChime()
		}
	}
	d.label("沉浸背景", x+64*k, y+449*k, 15*k, white)
	if btn(206, 449, 92, "房间", !a.wideView) {
		a.setWide(false)
	}
	if btn(308, 449, 92, "全景", a.wideView && a.wallpaper == "") {
		a.wallpaper = ""
		a.setWide(true)
	}
	if btn(438, 449, 134, "图片或视频", a.wideView && a.wallpaper != "") {
		i.pressed = false
		a.browseWallpaper()
		return
	}
	d.text("声道校准", x+33*k, y+496*k, 15*k, 0, 0, 500, 0, white)
	for j, s := range []string{"试听左侧", "试听右侧"} {
		if btn(206+102*float32(j), 496, 92, s, false) {
			a.playChime(j)
		}
	}
	if btn(438, 496, 134, []string{"反转左右  关", "反转左右  开"}[int(flag(a.reversed))], a.reversed) {
		a.reverseChannels(!a.reversed)
	}
	s := "开启记忆"
	if a.remember {
		s = "关闭并清空"
	}
	if btn(445, 335, 116, s, a.remember) {
		if err := a.savePrefs(!a.remember); err == nil {
			a.remember = !a.remember
		} else {
			a.notice("无法保存，请检查程序目录及 Prism.json")
		}
	}
	if btn(105, 556, 144, "翻转封套  B", a.flipped) {
		a.flipSleeve()
	}
	if btn(267, 556, 151, "搜索  Ctrl+F", false) {
		a.find()
	}
	if btn(431, 556, 145, "调音台  E", a.tuning) {
		a.openEQ()
	}
}
func (d *display) miniView(a *player, i *input, dt float32) {
	rl.BeginDrawing()
	defer rl.EndDrawing()
	rl.ClearBackground(rl.Blank)
	// 透明窗口使用独立的透明度混合因子，以保留抗锯齿边缘。
	rl.SetBlendFactorsSeparate(0x0302, 0x0303, 1, 0x0303, 0x8006, 0x8006)
	rl.BeginBlendMode(rl.BlendCustomSeparate)
	defer rl.EndBlendMode()
	if rl.IsCursorHidden() {
		rl.ShowCursor()
	}
	cx := d.w * .5
	cy := float32(126)
	size := float32(222)
	d.dropRack()
	d.dropInterior()
	if a.current() != nil {
		d.glow(cx, cy+84, 424, 106, alpha(rl.Black, .69))
		d.drawDeck(a, cx-18, cy, size, .67, -.10, -.054, 1, a.lift, 1)
	}
	a.miniFade = towards(a.miniFade, flag(rl.IsCursorOnScreen() || i.y >= 258 && i.y < 320 && i.x > 0 && i.x < d.w), dt*12)
	visibility = a.miniFade
	defer func() { visibility = 1 }()
	y := float32(284)
	box(cx-146, y-25, 292, 50, 23, alpha(dark, .97))
	rim(cx-146, y-25, 292, 50, 23, alpha(accent, .34))
	id := "play"
	if a.playing {
		id = "pause"
	}
	for j, s := range []string{"prev", id, "next", "lyrics", "focus"} {
		if i.button(s, "", cx+float32(j-2)*54, y, 1, accent) {
			switch j {
			case 0:
				a.step(-1, false)
			case 1:
				a.toggle()
			case 2:
				a.step(1, false)
			case 3:
				a.desktop = !a.desktop
			case 4:
				a.miniMode()
			}
		}
	}
	if i.wheel != 0 {
		a.nudgeVolume(i.wheel)
	}
	if time.Now().Before(a.volumeUntil) {
		box(cx-36, cy-16, 72, 32, 16, dark)
		d.label(fmt.Sprintf("%.0f%%", 100*a.audibleVolume()), cx, cy, 16, accent)
	}
}
func (d *display) liner(a *player, j jewel) {
	t := a.current()
	k := j.h / 400
	x := j.x - 156*k
	y := j.y - 141*k
	w := 315 * k
	visibility = ease(.78, 1, a.flip)
	defer func() { visibility = 1 }()
	title := t.album
	if title == "" {
		title = t.title
	}
	d.text("P R I S M     /     S I D E   B", x, y, 13*k, 0, w, 600, 2, accent)
	d.text(title, x, y+45*k, 23*k, 0, w, 700, 0, white)
	d.text(t.artist, x, y+78*k, 15*k, 0, w, 400, 0, sub)
	line(x, y+106*k, x+w, y+106*k, 1, alpha(accent, .45))
	n := 0
	for _, song := range a.tracks {
		if song != t && (t.album == "" || song.album != t.album) {
			continue
		}
		n++
		if n > 4 {
			continue
		}
		c := sub
		if song == t {
			c = accent
		}
		d.text(fmt.Sprintf("%02d    %s", n, song.title), x, y+(106+float32(n)*29)*k, 15*k, 0, w, 500, 0, c)
	}
	if a.song != nil {
		s := fmt.Sprintf("%s   /   %g kHz   /   %s", t.format, float64(a.song.rate)/1000, clock(a.song.length))
		if n > 4 {
			s += fmt.Sprintf("     共 %d 首", n)
		}
		d.text(s, x, y+271*k, 15*k, 0, w, 500, 2, accent)
	}
}
