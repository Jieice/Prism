package main

import (
	"encoding/binary"
	"math"
	"strings"
)

const noMatch = "未找到匹配，试试副歌或其他片段"

// 回环偶尔带有长静音。按采样点裁剪，两侧各保留约 20 毫秒，安静段内不改变相对音量。
func prepareExcerpt(wav []byte) []byte {
	if len(wav) < 46 || len(wav)%2 != 0 {
		return nil
	}
	hz := int(binary.LittleEndian.Uint32(wav[24:]))
	if hz < 50 {
		return nil
	}
	block := 2 * (hz / 50)
	peak := 0
	sample := func(i int) int { return absInt(int(int16(binary.LittleEndian.Uint16(wav[i:])))) }
	for i := 44; i+1 < len(wav); i += 2 {
		peak = max(peak, sample(i))
	}
	if peak <= 2 {
		return nil
	}
	lo, hi := len(wav), 44
	for i := 44; i+1 < len(wav); i += 2 {
		if sample(i) > max(2, peak/512) {
			lo = min(lo, i)
			hi = i + 2
		}
	}
	lo = max(44, lo-block)
	hi = min(len(wav), hi+block)
	if hi-lo < hz*2 {
		lo, hi = 44, len(wav)
	}
	out := make([]byte, 44+hi-lo)
	gain := max(1., min(32., 24000./float64(peak)))
	for i := lo; i < hi; i += 2 {
		v := float64(int16(binary.LittleEndian.Uint16(wav[i:])))
		binary.LittleEndian.PutUint16(out[44+i-lo:], uint16(int16(v*gain)))
	}
	return wavHeader(out, hz)
}

// 只改临时片段的播放速率，同时还原随变速产生的音高变化。
func speedExcerpt(wav []byte, ratio float64) []byte {
	hz := int(binary.LittleEndian.Uint32(wav[24:]))
	n := (len(wav) - 44) / 2
	count := min(12*hz, int(float64(n-1)/ratio))
	out := make([]byte, 44+count*2)
	for j := range count {
		pos := float64(j) * ratio
		i := int(pos)
		frac := pos - float64(i)
		b := wav[44+2*i:]
		l := float64(int16(binary.LittleEndian.Uint16(b)))
		r := float64(int16(binary.LittleEndian.Uint16(b[2:])))
		binary.LittleEndian.PutUint16(out[44+2*j:], uint16(int16(math.Round(l+(r-l)*frac))))
	}
	return wavHeader(out, hz)
}
func retryExcerpt(wav []byte, stop <-chan struct{}, lookup func([]byte) string) string {
	for _, ratio := range []float64{1 / 1.10, 1.10, math.Exp2(-1. / 12), math.Exp2(1. / 12)} {
		select {
		case <-stop:
			return "已取消"
		default:
		}
		b := speedExcerpt(wav, ratio)
		select {
		case <-stop:
			clear(b)
			return "已取消"
		default:
		}
		result := lookup(b)
		clear(b)
		if result != noMatch {
			return result
		}
	}
	return noMatch
}
func retryable(result string) bool { return result == noMatch || strings.Contains(result, "  ·  ") }
func (a *player) retryRecognition() {
	q := a.identify
	if q == nil || !q.system && q.track != a.current() || len(q.clip) == 0 || q.stop != nil || a.pending != nil || !retryable(q.result) {
		return
	}
	stop := make(chan struct{})
	q.stop = stop
	ch := make(chan recognitionReply, 1)
	q.done = ch
	a.pending = ch
	q.original = q.result
	q.result = ""
	clip := q.clip
	q.clip = nil
	go func() { defer clear(clip); ch <- recognitionReply{result: retryExcerpt(clip, stop, recognizeWAV)} }()
}
