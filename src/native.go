package main

/*
#cgo CFLAGS: -I${SRCDIR}/../.work/include -O2
#cgo LDFLAGS: -lcomdlg32 -lshell32 -lgdi32 -ldwmapi -lruntimeobject -luuid -lole32
#include "native.h"
#include "stb_image_resize2.h"
*/
import "C"
import (
	rl "github.com/gen2brain/raylib-go/raylib"
	"path/filepath"
	"runtime"
	"strings"
	"syscall"
	"unsafe"
)

func wide(s string) *C.uint16_t {
	p, _ := syscall.UTF16PtrFromString(strings.ReplaceAll(s, "\x00", ""))
	return (*C.uint16_t)(p)
}
func musicDir() string {
	var b [1024]uint16
	if C.musicPath((*C.uint16_t)(&b[0])) == 0 {
		return ""
	}
	return syscall.UTF16ToString(b[:])
}
func pick() []string {
	b := make([]uint16, 65536)
	if C.pickSongs(rl.GetWindowHandle(), (*C.uint16_t)(&b[0]), C.int(len(b))) == 0 {
		return nil
	}
	var fields []string
	for len(b) > 0 && b[0] != 0 {
		n := 0
		for n < len(b) && b[n] != 0 {
			n++
		}
		if n == len(b) {
			return nil
		}
		fields = append(fields, syscall.UTF16ToString(b[:n]))
		b = b[n+1:]
	}
	if len(fields) <= 1 {
		return fields
	}
	for i := 1; i < len(fields); i++ {
		fields[i] = filepath.Join(fields[0], fields[i])
	}
	return fields[1:]
}
func dropPaths() []string {
	p := C.takeDrop()
	if p == nil {
		return nil
	}
	defer C.free(unsafe.Pointer(p))
	var paths []string
	cursor := unsafe.Pointer(p)
	for *(*uint16)(cursor) != 0 {
		base := cursor
		n := 0
		for *(*uint16)(cursor) != 0 {
			n++
			cursor = unsafe.Add(cursor, 2)
		}
		paths = append(paths, syscall.UTF16ToString(unsafe.Slice((*uint16)(base), n)))
		cursor = unsafe.Add(cursor, 2)
	}
	return paths
}
func covered() bool   { return C.covered(rl.GetWindowHandle()) != 0 }
func idleWait(ms int) { C.idleWait(C.int(ms)) }
func cinema(on bool)  { C.setCinema(rl.GetWindowHandle(), C.int(flag(on))) }
func decorate()       { C.setupFrame(rl.GetWindowHandle()) }
func winCmd(cmd int)  { C.windowCmd(rl.GetWindowHandle(), C.int(cmd)) }
func raster(text string, size, weight, family int) rl.Texture2D {
	var w, h C.int
	p := C.raster(wide(text), C.int(size), C.int(weight), C.int(family), &w, &h)
	if p == nil {
		return rl.Texture2D{}
	}
	defer C.free(unsafe.Pointer(p))
	t := rl.LoadTextureFromImage(&rl.Image{Data: unsafe.Pointer(p), Width: int32(w), Height: int32(h), Mipmaps: 1, Format: rl.UncompressedR8g8b8a8})
	rl.SetTextureFilter(t, rl.FilterBilinear)
	return t
}

type source struct {
	s           *C.Source
	rate, depth int
	length      float64
}

func openAudio(path string) *source {
	t := map[string]int{".flac": 1, ".mp3": 2, ".wav": 3, ".ogg": 4}[strings.ToLower(filepath.Ext(path))]
	if t == 0 {
		return nil
	}
	s := C.openSong(wide(path), C.int(t))
	if s == nil {
		return nil
	}
	return &source{s, int(C.hz(s)), int(C.bits(s)), float64(C.duration(s))}
}
func (s *source) close() {
	if s != nil {
		C.closeSong(s.s)
		s.s = nil
	}
}
func (s *source) play() bool { return s.route(endpoint{}, false) }
func (s *source) pause()     { C.pauseSong(s.s) }
func (s *source) seek(v float64) bool {
	return C.seekSong(s.s, C.double(max(0.0, min(v, s.length)))) != 0
}
func (s *source) time() float64 { return float64(C.position(s.s)) }
func (s *source) read(dst []float32) int {
	n := C.sampleBlock(s.s, (*C.float)(&dst[0]), C.int(len(dst)/2))
	runtime.KeepAlive(dst)
	return int(n)
}
func volume(v float32) { C.setLevel(C.float(v * v)) }
func sendEQ(b *bank, rate int, instant bool) {
	C.tune((*C.double)(&b.filter[0][0]), C.int(b.n), C.double(b.trim), C.int(rate), C.int(flag(instant)))
}
func filterSamples(data []float32) {
	if len(data) >= 2 {
		C.applyEQ((*C.float)(&data[0]), C.int(len(data)/2))
	}
}
func exitAudio() { C.audioExit() }

// 在封面工作线程调用 raylib 已链接的缩放器，用完立即释放原图的中间缓冲。
func coverBuffer(size int) ([]byte, func()) {
	p := C.malloc(C.size_t(size))
	return unsafe.Slice((*byte)(p), size), func() { C.free(p) }
}
func shrinkCover(src, dst []byte, side, n int) bool {
	return C.stbir_resize_uint8_linear((*C.uchar)(&src[0]), C.int(side), C.int(side), 0, (*C.uchar)(&dst[0]), C.int(n), C.int(n), 0, C.STBIR_RGBA_PM) != nil
}

type endpoint struct{ id, name string }

func outputs() []endpoint {
	list := []endpoint{{name: "系统默认"}}
	var count C.uint
	ptr := C.listOutputs(&count)
	if ptr == nil {
		return list
	}
	defer C.free(unsafe.Pointer(ptr))
	for _, v := range unsafe.Slice(ptr, int(count)) {
		id := syscall.UTF16ToString(unsafe.Slice((*uint16)(unsafe.Pointer(&v.id[0])), len(v.id)))
		list = append(list, endpoint{id, C.GoString(&v.name[0])})
	}
	return list
}
func (s *source) route(out endpoint, exclusive bool) bool {
	return C.startSong(s.s, wide(out.id), C.int(flag(exclusive))) != 0
}
func streamRate() int                 { return int(C.streamRate()) }
func setGain(g float32, instant bool) { C.adjustGain(C.float(g), C.int(flag(instant))) }
func meterLevels() (v [2]float32)     { C.meterLevels((*C.float)(&v[0])); return }
func setMeter(on bool)                { C.setMeter(C.int(flag(on))) }

func exportPath() string {
	var path [32768]uint16
	if C.saveList(rl.GetWindowHandle(), (*C.uint16_t)(&path[0]), 32768) == 0 {
		return ""
	}
	return syscall.UTF16ToString(path[:])
}

func mediaConnect() bool {
	ok := C.connectMedia(rl.GetWindowHandle()) != 0
	C.watchOutputs(1)
	return ok
}
func mediaClose() {
	C.watchOutputs(0)
	C.disconnectMedia()
	C.toTray(nil, 0)
	C.desktopText(nil, nil, 0)
}
func (a *player) syncWindows() {
	t := a.current()
	if t == nil {
		return
	}
	if a.media && (a.lastTitle != t.title || a.lastArtist != t.artist || a.lastPlay != a.playing) && (a.playing || a.lastPlay) {
		a.lastTitle, a.lastArtist, a.lastPlay = t.title, t.artist, a.playing
		C.updateMedia(wide(t.title), wide(t.artist), C.int(flag(a.playing)))
	}
	if !a.desktop {
		if a.caption != "" {
			C.desktopText(nil, nil, 0)
			a.caption = ""
		}
		return
	}
	if a.lines == nil {
		a.lines = lyrics(t.path)
		if a.lines == nil {
			a.lines = []lyric{}
		}
	}
	main, sub := t.title, t.artist
	if pos, _ := a.position(); len(a.lines) > 0 && pos >= a.lineTime(0) {
		main, sub = a.lines[a.line()].pair(a.language)
	}
	key := main + "\n" + sub
	if key != a.caption {
		if !drawCaption(main, sub, true) {
			a.desktop = false
			a.notice("桌面歌词窗口不可用")
			return
		}
		a.caption = key
	}
}
func (a *player) hideTray() {
	if C.toTray(rl.GetWindowHandle(), 1) != 0 {
		a.tray = true
		a.options = false
	} else {
		a.notice("系统托盘不可用")
	}
}
func (a *player) miniMode() {
	if a.focus {
		a.immerse()
		a.journey = 0
		a.towardDeck = 0
	}
	a.mini = !a.mini
	a.options = false
	a.tuning = false
	a.list = false
	a.cancelDrag()
	a.drawer = 0
	a.console = 0
	a.miniFade = 1
	C.miniFrame(rl.GetWindowHandle(), C.int(flag(a.mini)))
}
func (a *player) actions() bool {
	event := false
	for cmd := C.takeAction(); cmd != 0; cmd = C.takeAction() {
		event = true
		switch cmd {
		case C.PR_TOGGLE:
			a.toggle()
		case C.PR_PLAY:
			if !a.playing {
				a.toggle()
			}
		case C.PR_PAUSE:
			if a.playing {
				a.toggle()
			}
		case C.PR_NEXT:
			a.step(1, false)
		case C.PR_PREV:
			a.step(-1, false)
		case C.PR_EXIT:
			a.exit = true
		case C.PR_DESKTOP:
			a.desktop = !a.desktop
		case C.PR_MINI:
			a.miniMode()
		case C.PR_RESTORE:
			C.toTray(rl.GetWindowHandle(), 0)
			a.tray = false
		}
	}
	return event
}

func balance(v float32)                       { C.setBalance(C.float(v)) }
func fadeSong()                               { C.fadeSong() }
func outputLost() bool                        { return C.outputLost() != 0 }
func enqueue(s, next *source, g float32) bool { return C.enqueue(s.s, next.s, C.float(g)) != 0 }
func dequeue(cancel bool) bool                { return C.dequeue(C.int(flag(cancel))) != 0 }

func mixRate(out endpoint) int { return int(C.getMixRate(wide(out.id))) }
func deviceChanged() int       { return int(C.deviceChanged()) }

func drawCaption(main, sub string, show bool) bool {
	return C.desktopText(wide(main), wide(sub), C.int(flag(show))) != 0
}
