package main

import (
	_ "embed"
	rl "github.com/gen2brain/raylib-go/raylib"
	"image/color"
	"math"
)

//go:embed shaders/stage.fs
var stageGL string

//go:embed shaders/vinyl.glsl
var vinylGL string

//go:embed shaders/jewel.fs
var jewelGL string

type C4 = color.RGBA

var white = C4{R: 252, G: 249, B: 243, A: 255}
var sub = C4{R: 199, G: 196, B: 193, A: 255}
var accent = C4{R: 244, G: 207, B: 157, A: 255}
var dark = C4{R: 20, G: 19, B: 22, A: 255}

var visibility float32 = 1

func visible(c C4) C4          { c.A = uint8(float32(c.A) * visibility); return c }
func alpha(c C4, v float32) C4 { c.A = uint8(255 * clamp(v, 0, 1)); return c }
func abs(x float32) float32 {
	if x < 0 {
		return -x
	}
	return x
}
func clamp(x, l, h float32) float32 { return min(max(x, l), h) }
func mix(a, b, t float32) float32   { return a + (b-a)*t }
func towards(a, b, t float32) float32 {
	if abs(a-b) < .0005 {
		return b
	}
	return mix(a, b, min(t, 1))
}
func flag(b bool) float32 {
	if b {
		return 1
	}
	return 0
}
func v(x, y float32) rl.Vector2            { return rl.NewVector2(x, y) }
func rect(x, y, w, h float32) rl.Rectangle { return rl.NewRectangle(x, y, w, h) }
func box(x, y, w, h, r float32, c C4) {
	if r > 0 {
		rl.DrawRectangleRounded(rect(x, y, w, h), min(1, 2*r/min(w, h)), 12, visible(c))
	} else {
		rl.DrawRectangleRec(rect(x, y, w, h), visible(c))
	}
}
func rim(x, y, w, h, r float32, c C4) {
	rl.DrawRectangleRoundedLinesEx(rect(x, y, w, h), min(1, 2*r/min(w, h)), 12, 1, visible(c))
}
func circle(x, y, r float32, c C4)        { rl.DrawCircleSector(v(x, y), r, 0, 360, 64, visible(c)) }
func line(x, y, x1, y1, w float32, c C4)  { rl.DrawLineEx(v(x, y), v(x1, y1), w, visible(c)) }
func arc(x, y, r, th, a, b float32, c C4) { rl.DrawRing(v(x, y), r-th/2, r+th/2, a, b, 40, visible(c)) }
func triangle(x, y, scale float32, c C4) {
	rl.DrawTriangle(v(x-scale*.40, y-scale*.56), v(x-scale*.40, y+scale*.56), v(x+scale*.52, y), visible(c))
}

type shader struct {
	rl.Shader
	loc map[string]int32
}

func build(code string) shader {
	return program("", code)
}
func program(vertex, code string) shader {
	s := rl.LoadShaderFromMemory(vertex, code)
	if s.ID == rl.GetShaderIdDefault() || s.ID == 0 {
		panic("GLSL shader failed to compile")
	}
	return shader{s, map[string]int32{}}
}
func (s shader) params(name string, a, b, c, d float32) {
	id, ok := s.loc[name]
	if !ok {
		id = rl.GetShaderLocation(s.Shader, name)
		s.loc[name] = id
	}
	rl.SetShaderValue(s.Shader, id, []float32{a, b, c, d}, rl.ShaderUniformVec4)
}

type textKey struct {
	word                 string
	size, weight, family int
}
type label struct {
	t   rl.Texture2D
	age int
}
type display struct {
	wall                        wallPlayer
	monitorShader               shader
	wideView                    bool
	deck                        turntable
	environment, cabinet, guard rl.Texture2D
	ambience                    int
	interior                    shader
	background                  rl.RenderTexture2D
	cached                      rackKey
	cacheValid                  bool
	stage, jewel, rack, panel   shader
	white, shadow               rl.Texture2D
	fonts                       map[textKey]*label
	slots                       [27]jewel
	frame                       int
	w, h, k                     float32
}

func texture(im *rl.Image) rl.Texture2D {
	t := rl.LoadTextureFromImage(im)
	rl.UnloadImage(im)
	rl.SetTextureFilter(t, rl.FilterBilinear)
	return t
}
func newDisplay() *display {
	d := &display{monitorShader: build(monitorGL), rack: build(rackGL), panel: build(panelGL), stage: build(stageGL), jewel: build(vinylGL + jewelGL), interior: build(roomGL), white: texture(rl.GenImageColor(2, 2, rl.White)), fonts: map[textKey]*label{}}
	im := rl.GenImageColor(256, 256, rl.Blank)
	d.shadow = texture(im)
	data := make([]C4, 256*256)
	for i := range data {
		x, y := float64(i%256)/128-1, float64(i/256)/128-1
		data[i] = alpha(rl.White, float32(math.Exp(-5.2*(x*x+y*y))))
	}
	rl.UpdateTexture(d.shadow, data)
	return d
}
func (d *display) begin() {
	d.frame++
	d.w = float32(rl.GetScreenWidth())
	d.h = float32(rl.GetScreenHeight())
	d.k = clamp(min(d.w/1220, d.h/795), .83, 1.38)
	if d.frame%90 == 0 {
		for key, ft := range d.fonts {
			if d.frame-ft.age > 95 {
				rl.UnloadTexture(ft.t)
				delete(d.fonts, key)
			}
		}
	}
}
func (d *display) releaseRoom() {
	d.dropInterior()
	d.deck.release()
	d.dropRack()
}
func (d *display) dropRack() {
	if d.cabinet.ID != 0 {
		rl.UnloadTexture(d.cabinet)
		d.cabinet = rl.Texture2D{}
	}
	if d.guard.ID != 0 {
		rl.UnloadTexture(d.guard)
		d.guard = rl.Texture2D{}
	}
	if d.background.ID != 0 {
		rl.UnloadRenderTexture(d.background)
		d.background = rl.RenderTexture2D{}
		d.cacheValid = false
	}
}
func (d *display) close() {
	for _, ft := range d.fonts {
		rl.UnloadTexture(ft.t)
	}
	d.releaseRoom()
	rl.UnloadShader(d.monitorShader.Shader)
	rl.UnloadShader(d.interior.Shader)
	rl.UnloadTexture(d.shadow)
	rl.UnloadTexture(d.white)
	rl.UnloadShader(d.stage.Shader)
	rl.UnloadShader(d.jewel.Shader)
	rl.UnloadShader(d.rack.Shader)
	rl.UnloadShader(d.panel.Shader)
}
func draw(tex rl.Texture2D, x, y, w, h float32, tint C4) {
	rl.DrawTexturePro(tex, rect(0, 0, float32(tex.Width), float32(tex.Height)), rect(x, y, w, h), v(0, 0), 0, visible(tint))
}
func (d *display) glow(x, y, w, h float32, c C4) { draw(d.shadow, x-w/2, y-h/2, w, h, c) }
func (d *display) text(s string, x, y, size, align, width float32, weight, fam int, c C4) float32 {
	if s == "" {
		return 0
	}
	// 小字以屏幕像素栅格化，避免把细笔画二次缩小。
	factor := float32(2)
	if size <= 21 {
		factor = 1
		size = max(size, 13)
	}
	key := textKey{s, int(size*factor + .5), weight, fam}
	l, ok := d.fonts[key]
	if !ok {
		l = &label{raster(s, key.size, key.weight, key.family), d.frame}
		d.fonts[key] = l
	}
	l.age = d.frame
	t := l.t
	w, h := float32(t.Width)/factor, float32(t.Height)/factor
	if width > 0 && w > width {
		r := []rune(s)
		if len(r) > 2 {
			return d.text(string(r[:min(len(r)-2, max(1, int(float32(len(r))*width/w)-1))])+"…", x, y, size, align, width, weight, fam, c)
		}
	}
	if c.A > 0 {
		draw(t, float32(math.Round(float64(x-align*w))), float32(math.Round(float64(y-h/2))), w, h, c)
	}
	return w
}
func (d *display) label(s string, x, y, size float32, c C4) { d.text(s, x, y, size, .5, 0, 400, 0, c) }
func (d *display) brand(x, y, k float32) {
	for i := 0; i < 4; i++ {
		r := (15 - float32(i)*3.4) * k
		col := []C4{accent, {R: 210, G: 165, B: 110, A: 255}, {R: 246, G: 222, B: 186, A: 255}, white}[i]
		arc(x, y, r, 2.45*k, 142-float32(i)*13, 438-float32(i)*18, col)
	}
	d.text("P R I S M", x+26*k, y-.6*k, 19*k, 0, 0, 700, 1, white)
}
