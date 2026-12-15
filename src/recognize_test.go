package main

import (
	"encoding/binary"
	"testing"
)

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
	a.pending = make(chan string, 1)
	q.done = a.pending
	a.pending <- "stale"
	a.pollRecognition()
	if a.pending != nil || a.identify != nil || q.result != "" {
		t.Fatal("stale response")
	}
}
func TestRecognitionResponse(t *testing.T) {
	for sample, want := range map[string]string{
		`{"status":"success","result":{"title":"Title","artist":"Band"}}`: "Title  ·  Band",
		`{"status":"success","result":null}`:                              "未找到匹配，试试副歌或其他片段",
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
