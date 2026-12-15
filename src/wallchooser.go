package main

import (
	"fmt"
	rl "github.com/gen2brain/raylib-go/raylib"
	"golang.org/x/sys/windows"
	"math"
	"os"
	"path/filepath"
	"strings"
)

type wallItem struct{ path, kind string }
type wallChooser struct {
	dir    string
	rows   []wallItem
	start  int
	status string
	ready  chan []wallItem
}

func (a *player) browseWallpaper() {
	dir, _ := windows.KnownFolderPath(windows.FOLDERID_Pictures, 0)
	if a.wallpaper != "" {
		dir = filepath.Dir(a.wallpaper)
	}
	a.cancelDrag()
	a.chooser = &wallChooser{}
	a.chooser.open(dir)
}
func wallEntries(dir string) []wallItem {
	folders := []wallItem{}
	if dir == "" {
		mask, err := windows.GetLogicalDrives()
		if err != nil {
			return nil
		}
		for n := 0; n < 26; n++ {
			if mask&(1<<n) == 0 {
				continue
			}
			root := fmt.Sprintf("%c:\\", 'A'+n)
			p, _ := windows.UTF16PtrFromString(root)
			if windows.GetDriveType(p) != windows.DRIVE_REMOTE {
				folders = append(folders, wallItem{root, "磁盘"})
			}
		}
		return folders
	}
	if !filepath.IsAbs(dir) || strings.HasPrefix(filepath.ToSlash(dir), "//") {
		return nil
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil
	}
	var files []wallItem
	for _, e := range entries {
		if e.Type()&os.ModeSymlink != 0 || strings.HasPrefix(e.Name(), ".") {
			continue
		}
		path := filepath.Join(dir, e.Name())
		if e.IsDir() {
			folders = append(folders, wallItem{path, "文件夹"})
			continue
		}
		if validWallpaper(path) {
			files = append(files, wallItem{path, strings.ToUpper(filepath.Ext(path)[1:])})
		}
	}
	return append(folders, files...)
}
func (p *wallChooser) open(dir string) {
	ch := make(chan []wallItem, 1)
	*p = wallChooser{dir: dir, ready: ch, status: "正在读取文件夹…"}
	go func() { ch <- wallEntries(dir) }()
}
func (p *wallChooser) poll() bool {
	if p == nil {
		return false
	}
	select {
	case list := <-p.ready:
		p.ready = nil
		p.rows = list
		p.status = ""
		if list == nil {
			p.status = "无法打开，请选择其他文件夹"
		} else if len(list) == 0 {
			p.status = "没有可用的图片或视频"
		}
		return true
	default:
		return false
	}
}
func (p *wallChooser) up() {
	if p.dir == "" {
		return
	}
	parent := filepath.Dir(p.dir)
	if parent == p.dir {
		parent = ""
	}
	p.open(parent)
}
func (d *display) wallPanel(a *player, i *input) {
	p := a.chooser
	k := min(d.k, d.h/540)
	x, y := d.w/2, d.h/2
	box(0, 0, d.w, d.h, 0, alpha(rl.Black, .66))
	box(x-312*k, y-250*k, 624*k, 500*k, 20*k, dark)
	rim(x-312*k, y-250*k, 624*k, 500*k, 20*k, alpha(accent, .25))
	if i.button("close", "", x+278*k, y-214*k, k, sub) || i.pressed && !i.over(x, y, 624*k, 500*k) {
		a.chooser = nil
		return
	}
	d.text("选择壁纸", x-282*k, y-214*k, 21*k, 0, 0, 700, 0, white)
	d.text("视频循环播放，始终静音", x-166*k, y-212*k, 13*k, 0, 0, 400, 0, sub)
	for j, name := range []string{"上一级", "此电脑", "桌面", "下载", "图片", "视频"} {
		bx, by := x+float32(j*96-240)*k, y-166*k
		hot := i.hit(bx, by, 90*k, 34*k)
		box(bx-44*k, by-16*k, 88*k, 32*k, 10*k, alpha(accent, .075+flag(hot)*.12))
		d.label(name, bx, by, 14*k, accent)
		if hot && i.pressed {
			switch j {
			case 0:
				p.up()
			case 1:
				p.open("")
			default:
				dir, _ := windows.KnownFolderPath([]*windows.KNOWNFOLDERID{windows.FOLDERID_Desktop, windows.FOLDERID_Downloads, windows.FOLDERID_Pictures, windows.FOLDERID_Videos}[j-2], 0)
				p.open(dir)
			}
			return
		}
	}
	dir := p.dir
	if dir == "" {
		dir = "此电脑"
	}
	d.text(dir, x-282*k, y-122*k, 14*k, 0, 565*k, 500, 0, sub)
	const count = 8
	p.start = max(0, min(len(p.rows)-count, p.start-int(math.Round(float64(i.wheel*3)))))
	if p.status != "" {
		d.label(p.status, x, y+35*k, 16*k, sub)
	}
	for j := p.start; j < min(len(p.rows), p.start+count); j++ {
		r := p.rows[j]
		cy := y + float32(-82+(j-p.start)*38)*k
		hot := i.hit(x, cy, 572*k, 37*k)
		if hot {
			box(x-289*k, cy-18*k, 578*k, 36*k, 9*k, alpha(accent, .11))
		}
		name := filepath.Base(r.path)
		if r.kind == "磁盘" {
			name = r.path
		}
		d.text(name, x-277*k, cy, 15*k, 0, 460*k, 500, 0, white)
		d.text(r.kind, x+275*k, cy, 13*k, 1, 80*k, 500, 0, accent)
		if hot && i.pressed {
			if r.kind == "磁盘" || r.kind == "文件夹" {
				p.open(r.path)
			} else {
				a.chooseWallpaper(r.path)
			}
			return
		}
	}
	if len(p.rows) > count {
		unit := 304 * k / float32(len(p.rows))
		box(x+294*k, y-101*k+float32(p.start)*unit, 3*k, max(8*k, count*unit), 2*k, alpha(accent, .5))
	}
	d.text("单击选择，滚轮翻页，也可以拖入文件", x-282*k, y+219*k, 13*k, 0, 0, 400, 0, sub)
	for j, name := range []string{"上一页", "下一页"} {
		bx := x + float32(172+j*78)*k
		cy := y + 219*k
		if i.hit(bx, cy, 72*k, 34*k) && i.pressed {
			p.start += (2*j - 1) * count
		}
		d.label(name, bx, cy, 14*k, accent)
	}
}
