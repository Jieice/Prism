package main

import (
	"bytes"
	"image"
	"image/png"
	"os"
	"path/filepath"
	"testing"
)

func TestCoverSelection(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "唱片.flac")
	encode := func(w, h int) []byte {
		var b bytes.Buffer
		if err := png.Encode(&b, image.NewGray(image.Rect(0, 0, w, h))); err != nil {
			t.Fatal(err)
		}
		return b.Bytes()
	}
	write := func(name string, p []byte) {
		if err := os.WriteFile(filepath.Join(dir, name), p, 0600); err != nil {
			t.Fatal(err)
		}
	}
	check := func(embedded []byte, w int) {
		t.Helper()
		im := bestCover(path, embedded)
		if im == nil || im.Bounds().Dx() != w {
			t.Fatalf("expected width %d", w)
		}
	}
	small := encode(300, 300)
	write("cover.jpg", encode(800, 800))
	check(small, 300)
	write("唱片.png", encode(640, 640))
	check(small, 640)
	check(encode(900, 900)[:40], 640)
	check(encode(750, 640), 750)
	write("唱片.png", encode(850, 200))
	check(small, 300)
	write("唱片.png", encode(640, 640)[:40])
	check(small, 300)
	check(nil, 800)
}
