package main

import (
	"encoding/binary"
	"os"
	"path/filepath"
	"testing"
)

func TestPhaseCancellation(t *testing.T) {
	const hz = 24000
	data := wavHeader(make([]byte, 44+4*hz), hz)
	binary.LittleEndian.PutUint16(data[22:], 2)
	binary.LittleEndian.PutUint32(data[28:], 4*hz)
	binary.LittleEndian.PutUint16(data[32:], 4)
	for j := 44; j < len(data); j += 4 {
		x := int16(((j-44)/4%100 - 50) * 300)
		binary.LittleEndian.PutUint16(data[j:], uint16(x))
		binary.LittleEndian.PutUint16(data[j+2:], uint16(-x))
	}
	path := filepath.Join(t.TempDir(), "stereo.wav")
	if err := os.WriteFile(path, data, 0600); err != nil {
		t.Fatal(err)
	}
	if prepareExcerpt(clipWAV(path, 0)) == nil {
		t.Error("two audible channels became silence")
	}
}

func TestRecognitionClip(t *testing.T) {
	for _, ext := range []string{"flac", "mp3", "wav", "ogg"} {
		path := fixture(t, ext)
		data := clipWAV(path, .5)
		if len(data) < 44 || string(data[:4]) != "RIFF" || string(data[8:12]) != "WAVE" || string(data[36:40]) != "data" {
			t.Fatal(ext, "wave")
		}
		rate := int(binary.LittleEndian.Uint32(data[24:]))
		if int(binary.LittleEndian.Uint32(data[40:])) != len(data)-44 || len(data) < rate*3 || len(data) > 44+rate*4 {
			t.Fatal(ext, len(data), rate)
		}
	}
}
func TestRecognitionConsent(t *testing.T) {
	a := player{song: &source{length: 100}, tracks: []*track{{}, {}}}
	a.askRecognition(98)
	if a.pending != nil || a.identify.start != 88 || a.identify.end != 100 {
		t.Fatal("unexpected request or range")
	}
	q := a.identify
	a.at = 1
	a.confirmRecognition()
	if a.pending != nil {
		t.Fatal("song changed")
	}
	a.pending = make(chan recognitionReply, 1)
	q.done = a.pending
	discard := []byte{1, 2, 3}
	a.pending <- recognitionReply{result: "stale", clip: discard}
	a.pollRecognition()
	if a.pending != nil || a.identify != nil || q.result != "" || discard[0] != 0 {
		t.Fatal("stale response")
	}
}
func TestRecognitionResponse(t *testing.T) {
	for sample, want := range map[string]string{
		`{"status":"success","result":{"title":"Title","artist":"Band"}}`: "Title  ·  Band",
		`{"status":"success","result":null}`:                              "未找到匹配，试试副歌或其他片段",
		`{"status":"error","error":{"error_code":900}}`:                   "请检查 AUDD_API_TOKEN",
		`{"status":"error","error":{"error_code":300}}`:                   "片段太短或无法解析，请换一段",
		`{"status":"error","error":{"error_code":500}}`:                   "片段太短或无法解析，请换一段",
		`{"status":"error","error":{"error_code":901}}`:                   quotaMessage,
	} {
		if got := recognitionResult([]byte(sample)); got != want {
			t.Fatal(got)
		}
	}
}

func TestSystemRecognitionConsent(t *testing.T) {
	a := player{at: -1}
	a.askSystem()
	a.confirmRecognition()
	if a.identify == nil || !a.identify.system || a.pending != nil || a.listening != nil {
		t.Fatal("empty library or premature capture")
	}
	done := make(chan listenResult, 1)
	a.listening = &listening{finished: done, cancel: make(chan struct{})}
	wav := make([]byte, 44+listenRate*2)
	for j := 44; j < len(wav); j += 2 {
		wav[j] = 38
	}
	done <- outputClip(wav)
	a.pollRecognition()
	if a.pending != nil || a.listening != nil || len(a.identify.clip) != len(wav) || binary.LittleEndian.Uint32(wav[24:]) != listenRate || binary.LittleEndian.Uint32(wav[40:]) != listenRate*2 {
		t.Fatal("unexpected capture result")
	}
	a.dismissRecognition()
	if a.identify != nil || a.pending != nil || wav[44] != 0 {
		t.Fatal("discard")
	}
	a.askSystem()
	a.listening = &listening{finished: done, cancel: make(chan struct{})}
	a.dismissRecognition()
	select {
	case <-a.listening.cancel:
	default:
		t.Fatal("capture not cancelled")
	}
	done <- listenResult{wav: []byte{1}}
	a.pollRecognition()
	if a.identify != nil || a.listening != nil || a.pending != nil {
		t.Fatal("cancelled capture was delivered")
	}
}
func TestOutputRejectsSilenceAndShortClips(t *testing.T) {
	for _, wav := range [][]byte{nil, make([]byte, 44+listenRate*2), make([]byte, 44+listenRate)} {
		if len(wav) == 44+listenRate {
			for j := 44; j < len(wav); j += 2 {
				wav[j] = 80
			}
		}
		if r := outputClip(wav); r.problem == "" || r.wav != nil {
			t.Fatal("empty or short capture accepted")
		}
	}
}
func TestRecognitionMix(t *testing.T) {
	for _, tc := range []struct{ l, r, want int16 }{{500, 900, 700}, {32000, 32000, 32000}, {-32768, -32768, -32768}, {0, 600, 300}, {900, -910, -910}, {-20000, 20000, -20000}} {
		b := monoWAV([]int16{tc.l, tc.r}, listenRate)
		if got := int16(binary.LittleEndian.Uint16(b[44:])); got != tc.want {
			t.Errorf("mix %+v got %d", tc, got)
		}
	}
	samples := make([]int16, 2*listenRate)
	for j := 0; j < len(samples); j += 2 {
		samples[j], samples[j+1] = 1000, -1000
	}
	wav := outputClip(monoWAV(samples, listenRate)).wav
	if len(wav) != 44+2*listenRate {
		t.Fatal("phase-cancelled loopback")
	}
	calls := 0
	lookup := func(b []byte) string { calls++; return noMatch }
	reply := identifyClip(wav, lookup)
	if calls != 1 || reply.result != noMatch || len(reply.clip) == 0 || wav[44] != 0 {
		t.Fatal("ordinary recognition")
	}
	clear(reply.clip)
	silent := wavHeader(make([]byte, 44+listenRate*2), listenRate)
	if r := identifyClip(silent, lookup); r.clip != nil || r.result == noMatch || r.result == "" || calls != 1 {
		t.Fatal("silence reached service")
	}
	if r := identifyClip(monoWAV(samples, listenRate), func([]byte) string { return quotaMessage }); r.clip != nil || r.result != quotaMessage {
		t.Fatal("quota")
	}
}
func TestRecognitionDevice(t *testing.T) {
	devs := []endpoint{{name: "default"}, {id: "earphones"}, {id: "speakers"}}
	a := player{output: devs[2]}
	a.askSystem()
	q := a.identify
	if q.device.id != "" {
		t.Fatal("default selection")
	}
	for _, want := range []int{1, 2, 0} {
		q.device = nextOutput(q.device, devs)
		if q.device != devs[want] || a.output != devs[2] || a.listening != nil {
			t.Fatal("output changed")
		}
	}
	if nextOutput(endpoint{id: "removed"}, devs) != devs[0] {
		t.Fatal("removed endpoint")
	}
}
