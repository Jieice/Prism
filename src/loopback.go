package main

/*
#include "native.h"
*/
import "C"
import (
	"encoding/binary"
	"runtime"
	"time"
	"unsafe"
)

const listenRate = 24000
const listenSeconds = 10

type listenResult struct {
	wav     []byte
	problem string
}
type listening struct {
	cancel   chan struct{}
	finished chan listenResult
	resume   *source
	since    time.Time
}

func recordOutput(cancel <-chan struct{}, seconds int, outputID string) listenResult {
	// 在同一线程初始化和释放 WASAPI 设备。
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	limit := listenRate * seconds
	device := C.beginListen(listenRate, C.int(limit), wide(outputID))
	if device == nil {
		return listenResult{problem: "无法打开所选输出，请检查设备或独占模式"}
	}
	defer func() {
		if device != nil {
			C.endListen(device, nil)
		}
	}()
	ticker := time.NewTicker(40 * time.Millisecond)
	defer ticker.Stop()
	deadline := time.NewTimer(time.Duration(seconds) * time.Second)
	defer deadline.Stop()
collect:
	for {
		select {
		case <-cancel:
			return listenResult{}
		case <-deadline.C:
			break collect
		case <-ticker.C:
			if int(C.listenFrames(device)) >= limit {
				break collect
			}
		}
	}
	samples := make([]int16, 2*limit)
	defer clear(samples)
	n := int(C.endListen(device, unsafe.Pointer(&samples[0])))
	device = nil
	return outputClip(monoWAV(samples[:2*n], listenRate))
}
func outputClip(wav []byte) listenResult {
	// 跳过静音和短暂的提示音。
	active := 0
	for j := 44; j+1 < len(wav); j += 2 {
		v := int16(binary.LittleEndian.Uint16(wav[j:]))
		if v > 2 || v < -2 {
			active++
		}
	}
	if active < listenRate/4 || len(wav) < 44+listenRate*2 {
		clear(wav)
		return listenResult{problem: "未听到足够的声音，请切换设备或提高音量"}
	}
	return listenResult{wav: wavHeader(wav, listenRate)}
}
func (a *player) askSystem() {
	if a.pending != nil {
		a.notice("上一次识曲还在进行中")
		return
	}
	if a.identify != nil || a.mini || a.listening != nil {
		return
	}
	a.identify = &identification{system: true, device: endpoint{name: "系统默认"}}
	a.cancelDrag()
	a.options = false
}
func (a *player) startListening() {
	q := a.identify
	if q == nil || !q.system || a.listening != nil || q.done != nil || a.pending != nil {
		return
	}
	a.stopChime()
	clear(q.clip)
	q.clip = nil
	q.result = ""
	l := &listening{cancel: make(chan struct{}), finished: make(chan listenResult, 1)}
	if a.playing && a.song != nil {
		a.toggle()
		l.resume = a.song
	}
	a.listening = l
	l.since = time.Now()
	id := q.device.id
	go func() { l.finished <- recordOutput(l.cancel, listenSeconds, id) }()
}
func (a *player) dismissRecognition() {
	if a.identify != nil {
		if a.identify.stop != nil {
			close(a.identify.stop)
		}
		clear(a.identify.clip)
		a.identify.clip = nil
		if a.listening != nil {
			close(a.listening.cancel)
		}
	}
	a.identify = nil
}
func (a *player) finishListening() bool {
	l := a.listening
	if l == nil {
		return false
	}
	if a.playing && a.identify != nil {
		a.dismissRecognition()
	}
	select {
	case r := <-l.finished:
		a.listening = nil
		if l.resume != nil && a.song == l.resume && !a.playing && !a.exit {
			a.toggle()
		}
		if q := a.identify; q != nil && q.system {
			q.clip = r.wav
			q.result = r.problem
		} else {
			clear(r.wav)
		}
	default:
	}
	return true
}
