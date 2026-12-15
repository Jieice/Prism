package main

import (
	"bytes"
	"compress/gzip"
	"embed"
	"encoding/binary"
	"io"

	rl "github.com/gen2brain/raylib-go/raylib"
)

//go:embed assets/deck.gz
var deckData []byte

//go:embed assets/room*.jpg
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
}
func (m *turntable) release() {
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
	t := a.current()
	pos, dur := a.position()
	progress := clamp(float32(pos/max(.01, dur)), 0, 1)
	sh := m.surface
	sh.params("lighting", float32(a.light), a.elapsed, 0, 0)
	sh.params("pose", yaw, pitch, roll, 0)
	sh.params("state", a.rotation, 1, opacity, flag(t.tex.ID > 0))
	sh.params("solo", 1, mix(1.70+.666*progress, 1.375, ease(.13, 1, lift)), lift, record)
	sh.params("tint", t.tint[0], t.tint[1], t.tint[2], 1/size)
	sh.params("region", 2*x/d.w-1, 1-2*y/d.h, 2*size/d.w, -2*size/d.h)
	// 唱标借用曲库的封面，材质销毁时不能连带释放它。
	albedo := m.material.GetMap(rl.MapAlbedo)
	old := albedo.Texture
	albedo.Texture = d.textureFor(t)
	rl.EnableDepthTest()
	rl.DrawMesh(m.mesh, m.material, rl.MatrixIdentity())
	rl.DisableDepthTest()
	albedo.Texture = old
}
func (d *display) dropInterior() {
	if d.environment.ID != 0 {
		rl.UnloadTexture(d.environment)
		d.environment = rl.Texture2D{}
	}
}
func (d *display) drawInterior(a *player) {
	if d.environment.ID == 0 || d.ambience != a.light {
		d.dropInterior()
		d.ambience = a.light
		name := [...]string{"assets/room0.jpg", "assets/room1.jpg", "assets/room2.jpg"}[a.light]
		data, err := rooms.ReadFile(name)
		if err != nil {
			panic(err)
		}
		d.environment = texture(rl.LoadImageFromMemory(".jpg", data, int32(len(data))))
	}
	d.interior.params("tone", a.hue[0], a.hue[1], a.hue[2], a.towardDeck)
	d.interior.params("view", d.w/d.h, a.chrome, float32(a.light), a.elapsed)
	rl.BeginShaderMode(d.interior.Shader)
	draw(d.environment, 0, 0, d.w, d.h, white)
	rl.EndShaderMode()
}
