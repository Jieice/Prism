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
