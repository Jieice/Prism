package main

/*
#cgo LDFLAGS: -lmfuuid
#include "native.h"
*/
import "C"
import (
	rl "github.com/gen2brain/raylib-go/raylib"
	"image"
	imagedraw "image/draw"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"syscall"
	"time"
	"unsafe"
)

type wallFrame struct {
	pixels        []byte
	width, height int
	at            time.Duration
	video         bool
}
type wallStream struct {
	frames chan wallFrame
	next   chan time.Duration
	stop   chan struct{}
}

func wallpaperKind(path string) string {
	switch strings.ToLower(filepath.Ext(path)) {
	case ".jpg", ".jpeg", ".png":
		return "image"
	case ".mp4", ".m4v", ".mov":
		return "video"
	}
	return ""
}
func validWallpaper(path string) bool {
	return wallpaperKind(path) != "" && filepath.IsAbs(path) && !strings.HasPrefix(filepath.ToSlash(path), "//") && !strings.ContainsAny(path[len(filepath.VolumeName(path)):], ":\x00\r\n")
}
func (a *player) chooseWallpaper(path string) {
	if !validWallpaper(path) {
		a.notice("请选择本地图片或视频")
		return
	}
	a.wallpaper = path
	a.setWide(true)
	a.options = false
	if !a.focus && !a.mini && a.current() != nil {
		a.immerse()
	}
	a.notice("正在打开壁纸，视频只播放画面")
}
func (a *player) browseWallpaper() {
	var path [32768]uint16
	if C.pickWallpaper(rl.GetWindowHandle(), (*C.uint16_t)(&path[0]), C.int(len(path))) != 0 {
		a.chooseWallpaper(syscall.UTF16ToString(path[:]))
	}
}
func readPicture(path string) wallFrame {
	f, err := os.Open(path)
	if err != nil {
		return wallFrame{}
	}
	defer f.Close()
	cfg, _, err := image.DecodeConfig(f)
	if err != nil || cfg.Width < 1 || cfg.Height < 1 || cfg.Width > 16384 || cfg.Height > 16384 || int64(cfg.Width)*int64(cfg.Height) > 24000000 {
		return wallFrame{}
	}
	if _, err = f.Seek(0, 0); err != nil {
		return wallFrame{}
	}
	im, _, err := image.Decode(f)
	if err != nil {
		return wallFrame{}
	}
	rgba := image.NewRGBA(im.Bounds())
	imagedraw.Draw(rgba, rgba.Bounds(), im, im.Bounds().Min, imagedraw.Src)
	return wallFrame{pixels: rgba.Pix, width: cfg.Width, height: cfg.Height}
}
func openWall(path string) *wallStream {
	s := &wallStream{make(chan wallFrame, 1), make(chan time.Duration, 1), make(chan struct{})}
	go s.decode(path)
	return s
}
func (s *wallStream) decode(path string) {
	defer close(s.frames)
	fi, err := os.Lstat(path)
	if err != nil || !fi.Mode().IsRegular() {
		return
	}
	if wallpaperKind(path) == "image" {
		s.frames <- readPicture(path)
		return
	}
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	var w, h C.int
	movie := C.movieOpen(wide(path), &w, &h)
	if movie == nil {
		return
	}
	defer C.movieClose(movie)
	f := wallFrame{pixels: make([]byte, int(w)*int(h)*4), width: int(w), height: int(h), video: true}
	var origin, stamp C.int64_t
	var base, interval, due time.Duration
	first := true
	for {
		select {
		case <-s.stop:
			return
		default:
		}
		switch C.movieRead(movie, unsafe.Pointer(&f.pixels[0]), &stamp) {
		case -1:
			return
		case 2:
			continue
		case 0:
			if first || C.movieRestart(movie) == 0 {
				return
			}
			first = true
			base = f.at + interval
			continue
		}
		if first {
			origin = stamp
			first = false
			interval = time.Second / 30
			f.at = base
		} else {
			pts := base + time.Duration(stamp-origin)*100
			if pts > f.at {
				interval = pts - f.at
			}
			f.at += interval
		}
		// 播放时钟落后时跳过过期的帧，避免高帧率视频逐渐慢放。
		if f.at+interval <= due {
			continue
		}
		// GPU 上传完成后才允许复用唯一的帧缓冲，暂停时停在此处。
		s.frames <- f
		select {
		case <-s.stop:
			return
		case due = <-s.next:
		}
	}
}

type wallPlayer struct {
	path    string
	stream  *wallStream
	texture rl.Texture2D
	video   bool
	queued  wallFrame
	clock   time.Duration
	last    time.Time
}

func (p *wallPlayer) close() {
	if p.stream != nil {
		close(p.stream.stop)
	}
	if p.texture.ID != 0 {
		rl.UnloadTexture(p.texture)
	}
	*p = wallPlayer{}
}
func (p *wallPlayer) tick(a *player) {
	if p.path != a.wallpaper {
		p.close()
		p.path = a.wallpaper
		if p.path != "" {
			p.stream = openWall(p.path)
		}
	}
	if p.stream == nil {
		return
	}
	now := time.Now()
	if !p.last.IsZero() && a.playing {
		p.clock += min(now.Sub(p.last), 100*time.Millisecond)
	}
	p.last = now
	if p.queued.pixels == nil {
		select {
		case f, ok := <-p.stream.frames:
			if !ok || len(f.pixels) == 0 {
				p.close()
				a.wallpaper = ""
				a.notice("无法读取壁纸，已恢复风景。视频可试 H.264 MP4")
				return
			}
			p.queued = f
		default:
			return
		}
	}
	f := p.queued
	if p.texture.ID != 0 && (!a.playing || p.clock < f.at) {
		return
	}
	if p.texture.ID == 0 {
		im := rl.Image{Data: unsafe.Pointer(&f.pixels[0]), Width: int32(f.width), Height: int32(f.height), Mipmaps: 1, Format: rl.UncompressedR8g8b8a8}
		p.texture = rl.LoadTextureFromImage(&im)
		p.video = f.video
		if p.texture.ID == 0 {
			p.close()
			a.wallpaper = ""
			a.notice("壁纸尺寸过大，已恢复风景")
			return
		}
		rl.SetTextureFilter(p.texture, rl.FilterBilinear)
		p.clock = 0
	} else {
		rl.UpdateTexture(p.texture, unsafe.Slice((*C4)(unsafe.Pointer(&f.pixels[0])), f.width*f.height))
	}
	p.queued = wallFrame{}
	if !f.video {
		p.stream = nil
		return
	}
	p.stream.next <- p.clock
}
