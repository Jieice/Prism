package main

import (
	"strings"
	"testing"
)

func TestParseLyrics(t *testing.T) {
	got := parseLyrics([]byte("\ufeff[offset:+1250]\n[ar:演唱者]\n[00:01.00][00:02.20]你好\n[00:02.20]你好\n[00:03.50]继续\n"))
	if len(got) != 3 {
		t.Fatalf("lines: %+v", got)
	}
	if got[0].sec != 2.25 || got[1].sec != 3.45 || got[0].text != "你好" || got[2].sec != 4.75 {
		t.Fatalf("offset, ordering, or duplicate timestamps: %+v", got)
	}
	malformed := parseLyrics([]byte("[00:01.50][nonsense][00:02.5] 测试 "))
	if len(malformed) != 2 || !strings.Contains(malformed[0].text, "nonsense") {
		t.Fatalf("tolerant malformed LRC: %+v", malformed)
	}
}
