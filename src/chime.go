package main

/*
#include "native.h"
*/
import "C"
import (
	"math"
	"sync"
	"time"
)

// 只合成一次。先是明亮的金属敲击，随后是一声较低、较短的落位音。
var rackChime = sync.OnceValue(func() []float32 {
	samples := make([]float32, C.CUE_SAMPLES)
	for j := range samples {
		t := float64(j) / C.CUE_HZ
		tone := func(t, hz, decay float64) float64 {
			if t <= 0 {
				return 0
			}
			p := 2 * math.Pi * hz * t
			return (1 - math.Exp(-t*1650)) * math.Exp(-t/decay) * (math.Sin(p) + .27*math.Exp(-t*105)*math.Sin(2.71*p) + .12*math.Exp(-t*360)*math.Sin(4.17*p))
		}
		samples[j] = float32((.086*tone(t, 1568, .032) + .075*tone(t-.048, 1046.5, .022) + .042*tone(t-.048, 393, .011)) * min(1, float64(len(samples)-1-j)/192))
	}
	return samples
})

func (a *player) cueAllowed(previous int) bool {
	return previous >= 0 && a.at != previous && a.song != nil && !a.quietRack && !a.sleeping && !a.tray && a.listening == nil && a.audibleVolume() > 0
}
func (a *player) manualTrack(idx, step int, resume bool) {
	previous := a.at
	a.selectTrack(idx, step, resume)
	if !a.cueAllowed(previous) || resume && !a.playing {
		return
	}
	a.playChime(-1)
}
func (a *player) reverseChannels(on bool) { a.reversed = on; C.reverseStereo(C.int(flag(on))) }
func (a *player) playChime(side int) {
	if a.audibleVolume() == 0 || a.listening != nil {
		a.notice("请先取消静音或结束识曲")
		return
	}
	data := rackChime()
	if C.playCue((*C.float)(&data[0]), wide(a.output.id), C.int(side)) == 0 {
		a.notice("无法播放提示音")
		return
	}
	if !a.playing {
		// 预留系统输出缓冲的时间，暂停时只短暂启动原设备。
		a.cueUntil = time.Now().Add(300 * time.Millisecond)
	}
}
func (a *player) stopChime() {
	C.stopCue()
	a.cueUntil = time.Time{}
}
