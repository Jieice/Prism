package main

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"unsafe"

	rl "github.com/gen2brain/raylib-go/raylib"
	"golang.org/x/sys/windows"
)

const appVersion = "2.4.5"
const releasesURL = "https://github.com/Jieice/Prism/releases/download/"

type updateAsset struct {
	version, link, digest string
	size                  int
}

func versionParts(s string) []uint16 {
	fields := strings.Split(s, ".")
	if len(fields) != 3 {
		return nil
	}
	parts := make([]uint16, 3)
	for j, f := range fields {
		n, err := strconv.ParseUint(f, 10, 16)
		if err != nil || strconv.Itoa(int(n)) != f {
			return nil
		}
		parts[j] = uint16(n)
	}
	return parts
}
func releaseAsset(data []byte, current string) (updateAsset, error) {
	var r struct {
		Tag               string `json:"tag_name"`
		Draft, Prerelease bool
		Assets            []struct {
			Name, Digest string
			URL          string `json:"browser_download_url"`
			Size         int
		}
	}
	var none updateAsset
	if json.Unmarshal(data, &r) != nil || !strings.HasPrefix(r.Tag, "v") || r.Draft || r.Prerelease {
		return none, errors.New("未取得有效的正式版信息")
	}
	ver := r.Tag[1:]
	next, now := versionParts(ver), versionParts(current)
	if next == nil || now == nil {
		return none, errors.New("版本号无效")
	}
	if slices.Compare(next, now) <= 0 {
		return none, nil
	}
	for _, f := range r.Assets {
		if f.Name != "Prism.exe" || f.URL != releasesURL+r.Tag+"/Prism.exe" || f.Size <= 0 || f.Size > 64<<20 {
			continue
		}
		digest, ok := strings.CutPrefix(f.Digest, "sha256:")
		b, err := hex.DecodeString(digest)
		if ok && err == nil && len(b) == sha256.Size {
			return updateAsset{ver, f.URL, strings.ToLower(digest), f.Size}, nil
		}
	}
	return none, errors.New("正式版缺少可校验的 Prism.exe")
}
func checkRelease(current string) (updateAsset, error) {
	u, _ := url.Parse("https://api.github.com/repos/Jieice/Prism/releases/latest")
	buf := make([]byte, 1<<20)
	n, _ := httpsGet(u, buf)
	if n <= 0 {
		return checkReleasePage(current)
	}
	return releaseAsset(buf[:n], current)
}
func (f updateAsset) matches(b []byte) bool {
	return len(b) == f.size && fmt.Sprintf("%x", sha256.Sum256(b)) == f.digest
}

// 匿名 API 限流时，从同一正式版读取随包发布的校验清单。
func checkReleasePage(current string) (updateAsset, error) {
	const page = "https://github.com/Jieice/Prism/releases/"
	u, _ := url.Parse(page + "latest")
	n, redirect := httpsGet(u, make([]byte, 1024))
	ver, ok := strings.CutPrefix(redirect, page+"tag/v")
	next, now := versionParts(ver), versionParts(current)
	if n != -1 || !ok || next == nil || now == nil {
		return updateAsset{}, errors.New("无法读取 GitHub 发布信息，请稍后重试")
	}
	if slices.Compare(next, now) <= 0 {
		return updateAsset{}, nil
	}
	base := releasesURL + "v" + ver + "/"
	data, err := downloadReleaseFile(base+"SHA256SUMS.txt", 4096)
	if err != nil {
		return updateAsset{}, errors.New("无法读取更新校验清单，请稍后重试")
	}
	return checksumAsset(data, ver)
}
func checksumAsset(data []byte, ver string) (updateAsset, error) {
	fields := strings.Fields(string(data))
	if len(fields) == 6 && fields[1] == "Prism.exe" && fields[2] == "#" && fields[3] == "v"+ver && fields[5] == "bytes" {
		digest, err := hex.DecodeString(fields[0])
		size, e := strconv.Atoi(fields[4])
		if err == nil && len(digest) == sha256.Size && e == nil && size > 0 && size <= 64<<20 {
			return updateAsset{ver, releasesURL + "v" + ver + "/Prism.exe", strings.ToLower(fields[0]), size}, nil
		}
	}
	return updateAsset{}, errors.New("更新校验清单无效")
}
func (f updateAsset) download() ([]byte, error) {
	data, err := downloadReleaseFile(f.link, f.size)
	if err != nil {
		return nil, err
	}
	if !f.matches(data) {
		return nil, errors.New("文件大小或 SHA-256 校验失败")
	}
	return data, nil
}
func downloadReleaseFile(link string, limit int) ([]byte, error) {
	buf := make([]byte, limit+1)
	for hop := 0; hop < 4; hop++ {
		u, err := url.Parse(link)
		if err != nil || u.Scheme != "https" || u.User != nil || u.Fragment != "" {
			break
		}
		if hop == 0 {
			if !strings.HasPrefix(link, releasesURL) {
				break
			}
		} else if u.Host != "release-assets.githubusercontent.com" && u.Host != "objects.githubusercontent.com" {
			break
		}
		n, next := httpsGet(u, buf)
		if n == -1 {
			link = next
			continue
		}
		if n <= 0 {
			break
		}
		return buf[:n], nil
	}
	return nil, errors.New("下载失败，请检查网络后重试")
}
func hasVersion(path, version string) bool {
	n, err := windows.GetFileVersionInfoSize(path, nil)
	if err != nil || n == 0 || n > 1<<20 {
		return false
	}
	data := make([]byte, n)
	if windows.GetFileVersionInfo(path, 0, n, unsafe.Pointer(&data[0])) != nil {
		return false
	}
	var info *windows.VS_FIXEDFILEINFO
	if windows.VerQueryValue(unsafe.Pointer(&data[0]), "\\", unsafe.Pointer(&info), &n) != nil || info == nil || uintptr(n) < unsafe.Sizeof(*info) || info.Signature != 0xfeef04bd {
		return false
	}
	v := versionParts(version)
	return v != nil && info.FileVersionMS == uint32(v[0])<<16|uint32(v[1]) && info.FileVersionLS == uint32(v[2])<<16
}
func moveNew(src, dst string) error {
	from, err := windows.UTF16PtrFromString(src)
	if err != nil {
		return err
	}
	to, err := windows.UTF16PtrFromString(dst)
	if err != nil {
		return err
	}
	return windows.MoveFile(from, to)
}

// 在同一卷暂存，备份和回滚均不覆盖已有文件。
func (f updateAsset) install(exe string, original os.FileInfo, data []byte, start func(string) error) error {
	current, err := os.Lstat(exe)
	if err != nil || original == nil || !current.Mode().IsRegular() || !os.SameFile(current, original) {
		return errors.New("主程序已变动，请重新打开 Prism")
	}
	if !f.matches(data) {
		return errors.New("安装文件校验失败")
	}
	dir, err := os.MkdirTemp(filepath.Dir(exe), "Prism-backup-*")
	if err != nil {
		return errors.New("程序目录不可写，请检查权限")
	}
	defer os.Remove(dir)
	stage, backup := filepath.Join(dir, "new.exe"), filepath.Join(dir, "Prism.exe")
	defer os.Remove(stage)
	if os.WriteFile(stage, data, 0600) != nil || !hasVersion(stage, f.version) {
		return errors.New("写入失败或 Windows 文件版本不符")
	}
	disk, err := os.ReadFile(stage)
	if err != nil || !f.matches(disk) {
		return errors.New("写入后校验失败")
	}
	if moveNew(exe, backup) != nil {
		return errors.New("无法备份，请检查程序目录权限")
	}
	rollback := func() error {
		if moveNew(backup, exe) != nil {
			return fmt.Errorf("请从 %s 恢复旧版", filepath.Base(dir))
		}
		return errors.New("安装或启动失败，已还原旧版")
	}
	saved, err := os.Stat(backup)
	if err != nil || !os.SameFile(saved, original) || moveNew(stage, exe) != nil {
		return rollback()
	}
	if start(exe) != nil {
		if moveNew(exe, stage) != nil {
			return fmt.Errorf("旧版保存在 %s", filepath.Base(dir))
		}
		return rollback()
	}
	return nil
}

type updateResult struct {
	asset updateAsset
	data  []byte
	err   error
}
type updateState struct {
	visible, installed bool
	result             chan updateResult
	updateResult
}

func (u *updateState) show() {
	u.visible = true
	if u.result == nil {
		u.begin(updateAsset{})
	}
}
func (u *updateState) hide() { u.visible = false; u.updateResult = updateResult{} }
func (u *updateState) begin(f updateAsset) {
	ch := make(chan updateResult, 1)
	u.result = ch
	u.updateResult = updateResult{asset: f}
	go func() {
		var r updateResult
		if f.link == "" {
			r.asset, r.err = checkRelease(appVersion)
		} else {
			r.asset = f
			r.data, r.err = f.download()
		}
		ch <- r
	}()
}
func (u *updateState) poll() bool {
	select {
	case r := <-u.result:
		u.result = nil
		if u.visible {
			u.updateResult = r
		}
		return true
	default:
		return false
	}
}

var programPath, _ = os.Executable()
var programInfo = func() os.FileInfo {
	f, err := os.Open(programPath)
	if err != nil {
		return nil
	}
	defer f.Close()
	info, _ := f.Stat()
	return info
}()

func (a *player) installUpdate() {
	u := &a.updates
	if a.remember && a.savePrefs(true) != nil {
		u.err = errors.New("无法保存播放设置，已停止安装")
		return
	}
	u.err = u.asset.install(programPath, programInfo, u.data, func(path string) error {
		cmd := exec.Command(path)
		cmd.Dir = filepath.Dir(path)
		if err := cmd.Start(); err != nil {
			return err
		}
		cmd.Process.Release()
		return nil
	})
	if u.err == nil {
		u.installed = true
		a.exit = true
	}
}
func (d *display) updatePanel(a *player, i *input) {
	u := &a.updates
	k := min(d.k, d.h/320)
	x, y := d.w/2, d.h/2
	box(0, 0, d.w, d.h, 0, alpha(rl.Black, .64))
	box(x-240*k, y-128*k, 480*k, 256*k, 20*k, dark)
	rim(x-240*k, y-128*k, 480*k, 256*k, 20*k, alpha(accent, .26))
	if i.button("close", "", x+207*k, y-92*k, k, sub) || i.pressed && !i.over(x, y, 480*k, 256*k) {
		u.hide()
		return
	}
	d.text("检查更新", x-208*k, y-91*k, 21*k, 0, 0, 700, 0, white)
	d.text("Prism  "+appVersion+"     /     GitHub 正式版", x-208*k, y-52*k, 14*k, 0, 0, 400, 0, sub)
	msg, action := "正在检查新版本…", ""
	switch {
	case u.result != nil:
		if u.asset.link != "" {
			msg = "正在下载并校验 Prism " + u.asset.version + "…"
		}
	case u.err != nil:
		msg = u.err.Error()
		action = "重新检查"
	case u.data != nil:
		msg = "Prism " + u.asset.version + " 校验通过，安装时将备份旧版"
		action = "更新并重启"
	case u.asset.link != "":
		msg = fmt.Sprintf("发现新版本 %s，下载大小 %.1f MiB", u.asset.version, float64(u.asset.size)/(1<<20))
		action = "下载更新"
	default:
		msg = "当前没有更高的正式版本"
		action = "完成"
	}
	d.text(msg, x-208*k, y, 16*k, 0, 418*k, 500, 0, white)
	if action == "" {
		d.label("可以关闭此窗口，安装前会再次确认", x, y+76*k, 14*k, sub)
		return
	}
	hot := i.hit(x, y+73*k, 180*k, 42*k)
	box(x-90*k, y+52*k, 180*k, 42*k, 13*k, alpha(accent, .12+.1*flag(hot)))
	d.label(action, x, y+73*k, 16*k, accent)
	if hot && i.pressed {
		switch {
		case u.err != nil:
			u.show()
		case u.data != nil:
			a.installUpdate()
		case u.asset.link != "":
			u.begin(u.asset)
		default:
			u.hide()
		}
	}
}
