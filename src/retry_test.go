package main

import (
	"bytes"
	"encoding/binary"
	"testing"
)

func TestExcerpt(t *testing.T) {
	const hz = 24000
	wav := wavHeader(make([]byte, 44+hz*6), hz)
	if prepareExcerpt(wav) != nil {
		t.Fatal("silence")
	}
	for j := 44 + hz; j < 44+5*hz; j += 2 {
		binary.LittleEndian.PutUint16(wav[j:], 100)
	}
	trimmed := prepareExcerpt(wav)
	if len(trimmed) != 44+hz*4+4*hz/50 || binary.LittleEndian.Uint16(trimmed[44+2*hz/50:]) != 3200 || wav[44+hz] != 100 {
		t.Fatal("trim or gain", len(trimmed))
	}
	for _, speed := range []float64{1 / 1.10, 1.10} {
		b := speedExcerpt(trimmed, speed)
		if len(b) != 44+2*int(float64((len(trimmed)-44)/2-1)/speed) || int(binary.LittleEndian.Uint32(b[40:])) != len(b)-44 {
			t.Fatal("rate", speed)
		}
	}
}
func TestRecognitionRetry(t *testing.T) {
	wav := wavHeader(make([]byte, 44+48000), 24000)
	result := recognitionResult([]byte(`{"status":"success","result":{"title":"Song"}}`))
	if !retryable(result) || retryable(quotaMessage) {
		t.Fatal(result)
	}
	for _, tc := range []struct {
		after          int
		response, want string
		attempts       int
	}{{0, noMatch, noMatch, 4}, {2, result, result, 2}, {1, quotaMessage, quotaMessage, 1}, {1, "cancel", "已取消", 1}} {
		stop := make(chan struct{})
		calls := 0
		var last []byte
		got := retryExcerpt(wav, stop, func(b []byte) string {
			calls++
			last = b
			if calls == tc.after {
				if tc.response != "cancel" {
					return tc.response
				}
				close(stop)
			}
			return noMatch
		})
		if got != tc.want || calls != tc.attempts || !bytes.Equal(last, make([]byte, len(last))) {
			t.Fatal(tc, got, calls)
		}
	}
}
