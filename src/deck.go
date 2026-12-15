package main

import (
	"bytes"
	"compress/gzip"
	"embed"
	"encoding/binary"
	"fmt"
	"io"

	rl "github.com/gen2brain/raylib-go/raylib"
)

//go:embed assets/deck.gz
var deckData []byte

//go:embed assets/room*.jpg assets/view*.jpg
var rooms embed.FS

//go:embed shaders/deck.vs
var deckVertex string

//go:embed shaders/deck.fs
var deckFragment string

//go:embed shaders/room.fs
var roomGL string

type turntable struct {
	mesh     rl.Mesh
	material rl.Material
	surface  shader
	samples  rl.RenderTexture2D
	shadows  rl.RenderTexture2D
}

// 模型由 tools/room/deck.py 生成，位置和法线以相同的比例量化。
func unpackDeck() rl.Mesh {
	reader, err := gzip.NewReader(bytes.NewReader(deckData))
	if err != nil {
		panic(err)
	}
	defer reader.Close()
	data, err := io.ReadAll(reader)
	if err != nil {
		panic(err)
	}
	le := binary.LittleEndian
	n, count := int(le.Uint32(data)), int(le.Uint32(data[4:]))
	data = data[8:]
	pos, normal, attr := make([]float32, n*3), make([]float32, n*3), make([]float32, n*2)
	for i := range n {
		for j := range 3 {
			pos[3*i+j] = float32(int16(le.Uint16(data[j*2:]))) / 30000
			normal[3*i+j] = float32(int16(le.Uint16(data[6+j*2:]))) / 30000
		}
		attr[i*2], attr[i*2+1] = float32(data[12]), float32(data[13])
		data = data[14:]
	}
	indices := make([]uint16, count)
	for i := range count {
		indices[i] = le.Uint16(data[2*i:])
	}
	return rl.Mesh{VertexCount: int32(n), TriangleCount: int32(count / 3), Vertices: &pos[0], Normals: &normal[0], Texcoords: &attr[0], Indices: &indices[0]}
}
func (m *turntable) load() {
	mesh := unpackDeck()
	rl.UploadMesh(&mesh, false)
	// 静态网格上传后保留索引指针，raylib 据此选择索引绘制。
	mesh.Vertices = nil
	mesh.Normals = nil
	mesh.Texcoords = nil
	m.mesh = mesh
	m.surface = program(deckVertex, vinylGL+deckFragment)
	m.material = rl.LoadMaterialDefault()
	m.material.Shader = m.surface.Shader
	m.surface.UpdateLocation(rl.ShaderLocMapNormal, rl.GetShaderLocation(m.surface.Shader, "depthMap"))
	m.surface.UpdateLocation(rl.ShaderLocMapMetalness, rl.GetShaderLocation(m.surface.Shader, "roomMap"))
}
func (m *turntable) dropShadows() {
	if m.shadows.ID != 0 {
		rl.UnloadRenderTexture(m.shadows)
		m.shadows = rl.RenderTexture2D{}
	}
}
func (m *turntable) dropSamples() {
	m.dropShadows()
	if m.samples.ID != 0 {
		rl.UnloadRenderTexture(m.samples)
		m.samples = rl.RenderTexture2D{}
	}
}

// 按唱臂抬起和视角偏转时的最大投影分配，控制区淡入淡出时复用同一块显存。
func (m *turntable) prepareSamples(size float32) bool {
	w, h := 2*int32(1.58*size+3), 2*int32(1.14*size+3)
	if m.samples.ID != 0 && (m.samples.Texture.Width != w || m.samples.Texture.Height != h) {
		m.dropSamples()
	}
	if m.samples.ID == 0 {
		// 颜色和深度共用约 8 字节每像素，额外显存控制在 56 MiB 内。
		if w <= 0 || h <= 0 || int64(w)*int64(h) > 7*1024*1024 {
			return false
		}
		m.samples = rl.LoadRenderTexture(w, h)
		if !rl.IsRenderTextureValid(m.samples) || !rl.FramebufferComplete(m.samples.ID) {
			m.dropSamples()
			return false
		}
		rl.SetTextureFilter(m.samples.Texture, rl.FilterBilinear)
	}
	return true
}
func (m *turntable) release() {
	m.dropSamples()
	if m.material.Maps != nil {
		rl.UnloadMesh(&m.mesh)
		rl.UnloadMaterial(m.material)
		*m = turntable{}
	}
}
func (d *display) drawDeck(a *player, x, y, size, pitch, yaw, roll, opacity, lift, record float32) {
	rl.DrawRenderBatchActive()
	m := &d.deck
	if m.material.Maps == nil {
		m.load()
	}
	w, h := d.w, d.h

	parent := rl.GetActiveFramebuffer()
	aa := m.prepareSamples(size)
	if !a.advanced || a.mini {
		m.dropShadows()
	} else if m.shadows.ID == 0 {
		m.shadows = rl.LoadRenderTexture(1024, 1024)
		if !rl.IsRenderTextureValid(m.shadows) || !rl.FramebufferComplete(m.shadows.ID) {
			m.dropShadows()
		}
	}
	var dst rl.Rectangle
	pixel := 1 / size
	if aa {
		buf := m.samples
		w, h = float32(buf.Texture.Width)/2, float32(buf.Texture.Height)/2
		dst = rect(float32(int(x-.69*size)), float32(int(y-.50*size)), w, h)
		x, y = x-dst.X, y-dst.Y
		rl.EnableFramebuffer(buf.ID)
		rl.Viewport(0, 0, buf.Texture.Width, buf.Texture.Height)
		rl.ClearBackground(rl.Blank)
		rl.DisableColorBlend()
		pixel *= .5
	} else {
		rl.EnableFramebuffer(parent)
	}
	t := a.current()
	pos, dur := a.position()
	progress := clamp(float32(pos/max(.01, dur)), 0, 1)
	sh := m.surface
	sh.params("lighting", float32(a.light), a.elapsed, flag(a.advanced), flag(a.advanced && d.environment.ID != 0))
	sh.params("controls", a.audibleVolume(), a.balance, flag(a.playing), flag(d.wall.video))
	if a.drag == "fader" {
		progress = a.scrub
	}
	sh.params("pose", yaw, pitch, roll, progress)
	sh.params("state", a.rotation, flag(aa), opacity, flag(t.tex.ID > 0))
	sh.params("solo", 1, mix(1.70+.666*progress, 1.375, ease(.13, 1, lift)), lift, record)
	sh.params("tint", t.tint[0], t.tint[1], t.tint[2], pixel)
	sh.params("region", 2*x/w-1, 1-2*y/h, 2*size/w, -2*size/h)
	// 唱标借用曲库的封面，材质销毁时不能连带释放它。
	albedo := m.material.GetMap(rl.MapAlbedo)
	old := albedo.Texture
	albedo.Texture = d.textureFor(t)
	env := m.material.GetMap(rl.MapMetalness)
	if a.advanced {
		env.Texture = d.scenery()
	}
	rl.EnableDepthTest()
	keyX := [3]float32{-.83, .43, -.69}[a.light]
	keyY := float32(-.72)
	depth := m.material.GetMap(rl.MapNormal)
	if m.shadows.ID != 0 {
		rl.EnableFramebuffer(m.shadows.ID)
		rl.Viewport(0, 0, 1024, 1024)
		rl.ClearBackground(rl.White)
		sh.params("shadowView", keyX, keyY, 1, 0)
		rl.DrawMesh(m.mesh, m.material, rl.MatrixIdentity())
		depth.Texture = m.shadows.Texture
		if aa {
			rl.EnableFramebuffer(m.samples.ID)
			rl.Viewport(0, 0, m.samples.Texture.Width, m.samples.Texture.Height)
		} else {
			rl.EnableFramebuffer(parent)
			rl.Viewport(0, 0, int32(d.w), int32(d.h))
		}
	}
	sh.params("shadowView", keyX, keyY, 0, flag(m.shadows.ID != 0))
	rl.DrawMesh(m.mesh, m.material, rl.MatrixIdentity())
	rl.DisableDepthTest()
	albedo.Texture = old
	env.Texture = rl.Texture2D{}
	depth.Texture = rl.Texture2D{}
	if aa {
		rl.EnableColorBlend()
		rl.EnableFramebuffer(parent)
		// 窗口大小变化后 rlgl 可能仍报告初始帧缓冲尺寸。
		rl.Viewport(0, 0, int32(d.w), int32(d.h))
		// 像素中心对齐，双线性过滤恰好合并四个样本。预乘透明度避免轮廓发黑。
		rl.BeginBlendMode(rl.BlendAlphaPremultiply)
		rl.DrawTexturePro(m.samples.Texture, rect(0, 0, 2*w, -2*h), dst, v(0, 0), 0, rl.White)
		rl.EndBlendMode()
		if a.mini {
			rl.BeginBlendMode(rl.BlendCustomSeparate)
		}
	}
}
func (d *display) scenery() rl.Texture2D {
	if d.wall.texture.ID != 0 {
		return d.wall.texture
	}
	return d.environment
}
func (d *display) dropInterior() {
	d.wall.close()
	if d.environment.ID != 0 {
		rl.UnloadTexture(d.environment)
		d.environment = rl.Texture2D{}
	}
}
func (d *display) drawInterior(a *player) {
	if d.environment.ID == 0 || d.ambience != a.light || d.wideView != a.wideView {
		d.dropInterior()
		d.ambience = a.light
		d.wideView = a.wideView
		name := fmt.Sprintf("assets/room%d.jpg", a.light)
		if a.wideView {
			name = fmt.Sprintf("assets/view%d.jpg", a.light)
		}
		data, err := rooms.ReadFile(name)
		if err != nil {
			panic(err)
		}
		d.environment = texture(rl.LoadImageFromMemory(".jpg", data, int32(len(data))))
	}
	if a.wideView {
		d.wall.tick(a)
	}
	tex := d.scenery()
	d.interior.params("wall", flag(a.wideView), flag(d.wall.video), float32(tex.Width)/float32(tex.Height), flag(d.wall.texture.ID != 0))
	d.interior.params("tone", a.hue[0], a.hue[1], a.hue[2], a.towardDeck)
	_, cy, size := d.discSize(a)
	d.interior.params("desk", size/d.h, ease(.13, .52, a.journey), flag(a.advanced), cy/d.h)
	d.interior.params("view", d.w/d.h, a.chrome, float32(a.light), a.elapsed)
	rl.BeginShaderMode(d.interior.Shader)
	draw(tex, 0, 0, d.w, d.h, white)
	rl.EndShaderMode()
}
