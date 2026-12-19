package main

import (
	rl "github.com/gen2brain/raylib-go/raylib"
	"golang.org/x/sys/windows"
	"os"
	"path/filepath"
	"runtime"
	"runtime/debug"
	"strings"
	"time"
)

func init() { runtime.LockOSThread() }
func window(hidden bool) {
	flags := uint32(rl.FlagWindowUndecorated | rl.FlagWindowAlwaysRun | rl.FlagWindowResizable | rl.FlagMsaa4xHint | rl.FlagWindowHidden)
	rl.SetConfigFlags(flags)
	rl.InitWindow(1320, 828, "Prism")
	rl.SetExitKey(0)
	decorate()
	if !hidden {
		mw, mh := rl.GetMonitorWidth(0), rl.GetMonitorHeight(0)
		w, h := min(1320, mw-64), min(828, mh-88)
		rl.SetWindowSize(w, h)
		rl.SetWindowPosition((mw-w)/2, (mh-h)/2-14)
	}
}
func (a *player) keys() bool {
	event := a.actions()
	ctrl := rl.IsKeyDown(rl.KeyLeftControl) || rl.IsKeyDown(rl.KeyRightControl)
	for ch := rl.GetCharPressed(); ch > 0; ch = rl.GetCharPressed() {
		if q := a.activeQuery(); q != nil && !ctrl && ch >= 32 {
			q.typeText(string(rune(ch)))
			event = true
		} else if a.findLyrics == nil && a.findArt == nil && a.searching && a.list && !ctrl && ch >= 32 && len(a.query) < 256 {
			a.query += string(rune(ch))
			a.scroll = 0
			a.dirty = true
			event = true
		}
	}
	if paths := dropPaths(); len(paths) > 0 {
		if len(paths) == 1 && wallpaperKind(paths[0]) != "" && !a.mini && a.identify == nil && a.findArt == nil && a.findLyrics == nil {
			a.chooseWallpaper(paths[0])
		} else {
			a.add(paths)
		}
		event = true
	}
	// 按下和松开可能同时进入一帧，依次处理队列里的每次按下。
	for key := rl.GetKeyPressed(); key != 0; key = rl.GetKeyPressed() {
		event = true
		if a.chooser != nil {
			switch key {
			case rl.KeyEscape:
				a.chooser = nil
			case rl.KeyBackspace:
				a.chooser.up()
			case rl.KeyPageDown:
				a.chooser.start += 8
			case rl.KeyPageUp:
				a.chooser.start -= 8
			}
			continue
		}
		if a.updates.visible {
			if key == rl.KeyEscape {
				a.updates.hide()
			}
			continue
		}
		if q := a.activeQuery(); q != nil && key != rl.KeyEscape {
			if key == rl.KeyEnter || key == rl.KeyKpEnter {
				if a.findArt != nil {
					a.findArt.search(false)
				} else {
					a.findLyrics.search(false)
				}
			} else {
				q.key(key, ctrl)
			}
			continue
		}
		if a.findArt != nil {
			if key == rl.KeyEscape {
				a.closeArtPicker()
			}
			continue
		}
		if a.findLyrics != nil {
			if key == rl.KeyEscape {
				a.closeLyricsPicker()
			}
			continue
		}
		if a.identify != nil {
			if key == rl.KeyEscape {
				a.dismissRecognition()
			}
			continue
		}
		if a.searching && a.list {
			switch key {
			case rl.KeyEscape:
				a.searching = false
				a.query = ""
				a.dirty = true
			case rl.KeyBackspace:
				r := []rune(a.query)
				if len(r) > 0 {
					a.query = string(r[:len(r)-1])
					a.dirty = true
					a.scroll = 0
				}
			case rl.KeyV:
				if ctrl {
					a.query = cleaned(a.query + strings.TrimSpace(rl.GetClipboardText()))
					a.dirty = true
					a.scroll = 0
				}
			case rl.KeyEnter:
				if ids := a.filtered(); len(ids) > 0 {
					a.playResult(ids, ids[0])
				}
			}
			continue
		}
		if a.mini && (key == rl.KeyQ || key == rl.KeyF || key == rl.KeyF11 || key == rl.KeyL || key == rl.KeyE) {
			a.miniMode()
		}
		switch key {
		case rl.KeyW:
			if a.focus {
				a.setWide(!a.wideView)
			}
		case rl.KeyG:
			if a.focus {
				a.advanced = !a.advanced
				a.artRevision++
				a.notice([]string{"轻量画质", "高级画质"}[int(flag(a.advanced))])
			}
		case rl.KeyH:
			if a.focus {
				a.setScene((a.light + 1) % len(scenes))
				a.notice(scenes[a.light])
			}
		case rl.KeyR:
			if !ctrl && !a.options && !a.tuning && !a.list {
				a.askSystem()
			}
		case rl.KeyP:
			a.miniMode()
		case rl.KeyD:
			a.desktop = !a.desktop
		case rl.KeyT:
			a.hideTray()
		case rl.KeyB:
			a.flipSleeve()
		case rl.KeyS:
			if ctrl {
				a.favorite(a.current())
			}
		case rl.KeyComma:
			if ctrl {
				if a.mini {
					a.miniMode()
				}
				a.cancelDrag()
				a.options = !a.options
				a.tuning = false
				a.list = false
			}
		case rl.KeyLeftBracket:
			a.adjustDelay(-100)
		case rl.KeyRightBracket:
			a.adjustDelay(100)
		case rl.KeyF5:
			go gather([]string{musicDir()}, a.files)
			a.notice("已重新扫描音乐文件夹")
		case rl.KeyO:
			if rl.IsKeyDown(rl.KeyLeftControl) || rl.IsKeyDown(rl.KeyRightControl) {
				a.add(pick())
			}
		case rl.KeySpace:
			a.toggle()
		case rl.KeyEscape:
			a.back()
		case rl.KeyL:
			if a.focus {
				a.immerse()
			}
			a.showLyrics = !a.showLyrics
		case rl.KeyQ:
			a.openList()
		case rl.KeyF, rl.KeyF11:
			if key == rl.KeyF && ctrl {
				a.find()
			} else {
				a.immerse()
			}
		case rl.KeyE:
			a.openEQ()
		case rl.KeyM:
			a.mute()
		case rl.KeyLeft, rl.KeyRight:
			step := 1
			if key == rl.KeyLeft {
				step = -1
			}
			if rl.IsKeyDown(rl.KeyLeftShift) || rl.IsKeyDown(rl.KeyRightShift) {
				pos, _ := a.position()
				a.seek(pos + float64(5*step))
			} else {
				a.step(step, false)
			}
		case rl.KeyUp:
			a.nudgeVolume(1)
		case rl.KeyDown:
			a.nudgeVolume(-1)
		}
	}
	return event
}
func watch(dir string, out chan<- []string) {
	if dir == "" {
		return
	}
	h, err := windows.FindFirstChangeNotification(dir, true, windows.FILE_NOTIFY_CHANGE_FILE_NAME|windows.FILE_NOTIFY_CHANGE_DIR_NAME)
	if err != nil {
		return
	}
	defer windows.FindCloseChangeNotification(h)
	for {
		n, err := windows.WaitForSingleObject(h, windows.INFINITE)
		if err != nil || n != windows.WAIT_OBJECT_0 {
			return
		}
		time.Sleep(520 * time.Millisecond)
		if windows.FindNextChangeNotification(h) != nil {
			return
		}
		gather([]string{dir}, out)
	}
}
func main() {
	hidden := len(os.Args) > 1 && os.Args[1] == "--hidden"
	rl.SetTraceLogLevel(rl.LogWarning)
	window(hidden)
	defer rl.CloseWindow()
	d := newDisplay()
	defer d.close()
	a := newPlayer()
	if hidden {
		a.mute()
	} else {
		exe, _ := os.Executable()
		a.loadPrefs(filepath.Join(filepath.Dir(exe), "Prism.json"))
		a.media = mediaConnect()
		defer mediaClose()
	}
	if len(os.Args) > 1 {
		a.resumePath = ""
	}
	resume := a.resumePath
	defer a.close()
	defer func() {
		if a.remember && !a.updates.installed {
			a.savePrefs(true)
		}
	}()
	go func() {
		args := os.Args[1:]
		if hidden {
			args = args[1:]
		}
		if len(args) > 0 {
			if len(args) == 1 && isPlaylist(args[0]) {
				a.files <- append([]string{"@playlist"}, readPlaylist(args[0])...)
			} else {
				gather(args, a.files)
			}
		} else if resume != "" {
			gather([]string{resume}, a.files)
		}
		gather([]string{musicDir()}, a.files)
	}()
	go watch(musicDir(), a.files)
	then := time.Now()
	shown := false
	animateUntil := then.Add(2 * time.Second)
	var previous rl.Vector2
	var nextProbe time.Time
	occluded := false
	for !rl.WindowShouldClose() && !a.exit {
		now := time.Now()
		dt := clamp(float32(now.Sub(then).Seconds()), .001, .07)
		then = now
		p := rl.GetMousePosition()
		inputEvent := a.keys() || p != previous || rl.IsMouseButtonPressed(0) || rl.IsMouseButtonReleased(0) || rl.GetMouseWheelMove() != 0 || rl.IsWindowResized()
		minimized := rl.IsWindowMinimized()
		if hidden || !shown || rl.IsWindowFocused() || inputEvent {
			occluded = false
			nextProbe = time.Time{}
		} else if !minimized && !now.Before(nextProbe) {
			occluded = covered()
			nextProbe = now.Add(250 * time.Millisecond)
		}
		asleep := minimized || occluded || a.tray
		wake := a.sleeping && !asleep
		if !a.sleeping && asleep {
			d.releaseRoom()
			pending := a.arts
			a.sleep(true)
			// 等最后一次解码结束再归还内存，主线程仍可处理播放和恢复窗口。
			go func() {
				for range pending {
				}
				debug.FreeOSMemory()
			}()
		} else if wake {
			a.sleep(false)
		}
		event := wake || inputEvent || len(a.arts) > 0 || len(a.files) > 0 || len(a.results) > 0 || len(a.catalog) > 0 || a.indexing
		if inputEvent {
			a.activity = now
		}
		previous = p
		a.update(dt)
		a.syncWindows()
		event = a.pollRecognition() || event
		event = a.pollArtPicker() || event
		event = a.pollLyricsPicker() || event
		event = a.chooser.poll() || event
		event = a.updates.poll() || event
		if asleep {
			// 歌曲结束由音频回调唤醒。最小化后只需偶尔检查新增文件。
			delay := 250
			if (minimized || a.tray) && !a.normalize {
				delay = 1000
			}
			if a.desktop && a.playing || (!a.deadline.IsZero() && time.Until(a.deadline) < 16*time.Second) {
				delay = 60
			}
			if len(a.files) > 0 {
				delay = 0
			}
			idleWait(delay)
			rl.PollInputEvents()
			continue
		}
		if event || (a.focus && d.wall.stream != nil && d.wall.texture.ID == 0) || a.flip != flag(a.flipped) || a.playing || a.drag != "" || now.Before(a.until) || now.Before(a.volumeUntil) || a.reveal < 1 || a.journey != flag(a.focus) || a.console != flag(a.tuning) || a.speed != flag(a.playing) || (a.focus && a.lift != flag(!a.playing)) || (a.chrome > 0 && a.chrome < 1) {
			animateUntil = now.Add(820 * time.Millisecond)
		}
		if now.After(animateUntil) {
			idleWait(150)
			rl.PollInputEvents()
			continue
		}
		d.begin()
		i := poll()
		d.render(a, i, dt)
		if !hidden && !shown {
			rl.ClearWindowState(rl.FlagWindowHidden)
			shown = true
		}
		period := time.Second / 60
		if !rl.IsWindowFocused() {
			period = time.Second / 24
		}
		if a.playing && a.drawer == 0 && a.offset == 0 && a.reveal == 1 && a.journey == flag(a.focus) && a.console == flag(a.tuning) && now.After(a.until) && !event && a.drag == "" {
			period = max(period, time.Second/40)
		}
		if left := period - time.Since(now); left > 0 {
			time.Sleep(left)
		}
	}
}
