package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestWatch(t *testing.T) {
	folder, err := os.MkdirTemp("../.work", "watch-")
	if err != nil {
		t.Fatal(err)
	}
	ch := make(chan []string, 4)
	go watch(folder, ch)
	time.Sleep(180 * time.Millisecond)
	data, err := os.ReadFile("../.work/samples/测试 wav.wav")
	if err != nil {
		t.Skip("test fixture absent")
	}
	p := filepath.Join(folder, "新歌.wav")
	if err = os.WriteFile(p, data, 0600); err != nil {
		t.Fatal(err)
	}
	select {
	case paths := <-ch:
		if len(paths) != 1 || !strings.HasSuffix(paths[0], "新歌.wav") {
			t.Fatal(paths)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("change event missing")
	}
}
