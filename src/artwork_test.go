package main

import (
	"bytes"
	"image"
	"image/jpeg"
	"image/png"
	"os"
	"path/filepath"
	"testing"
)

func TestFrontRanking(t *testing.T) {
	payload := []byte(`{"recordings":[{"title":"Song","artist-credit":[{"name":"Singer"}],"releases":[
 {"title":"Hits","artist-credit":[{"name":"Various Artists"}],"release-group":{"id":"00000000-0000-0000-0000-000000000001","primary-type":"Album"}},
 {"title":"LP","artist-credit":[{"name":"Singer"}],"release-group":{"id":"00000000-0000-0000-0000-000000000002","primary-type":"Album"}},
 {"title":"LP deluxe","release-group":{"id":"00000000-0000-0000-0000-000000000002"}},
 {"title":"Invalid","release-group":{"id":"bad"}}]}]}`)
	q := artRequest{title: "Song", artist: "Singer"}
	if picks := rankArtwork(payload, q); len(picks) != 2 || picks[0].album != "LP" {
		t.Fatal(picks)
	}
	q.album = "Hits"
	if picks := rankArtwork(payload, q); len(picks) != 2 || picks[0].album != "Hits" {
		t.Fatal(picks)
	}
	q.title = "Song (Live)"
	if picks := rankArtwork(payload, q); len(picks) != 0 {
		t.Fatal(picks)
	}
}
func TestFrontStorage(t *testing.T) {
	original := coverDir
	coverDir = filepath.Join(t.TempDir(), "Prism.covers")
	defer func() { coverDir = original }()
	dir := t.TempDir()
	path := filepath.Join(dir, "曲目.flac")
	audio := []byte("fixture")
	if err := os.WriteFile(path, audio, 0600); err != nil {
		t.Fatal(err)
	}
	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	name := coverFile(path, info)
	var buf bytes.Buffer
	if err = jpeg.Encode(&buf, image.NewGray(image.Rect(0, 0, 240, 320)), nil); err != nil {
		t.Fatal(err)
	}
	if err = storeFront(name, buf.Bytes()); err != nil {
		t.Fatal(err)
	}
	if got := cover(basic(path)); got.pixels == nil || got.pixels.Bounds().Dx() != 240 {
		t.Fatal("saved cover not loaded")
	}
	if coverFile(filepath.Join(dir, "other.flac"), info) == name {
		t.Fatal("shared file")
	}
	if err = os.Remove(name); err != nil {
		t.Fatal(err)
	}
	if savedCover(path, info) != nil {
		t.Fatal("undo")
	}
	data, err := os.ReadFile(path)
	if err != nil || !bytes.Equal(data, audio) {
		t.Fatal("audio changed")
	}
	if entries, err := os.ReadDir(dir); err != nil || len(entries) != 1 {
		t.Fatal("music directory changed")
	}
}
func TestCloudChoices(t *testing.T) {
	payload := []byte(`{"result":{"songs":[
 {"name":"Song","ar":[{"name":"Other"}],"al":{"picUrl":"https://p1.music.126.net/1.jpg"}},
 {"name":"Song","ar":[{"name":"Band"}],"al":{"name":"Live","picUrl":"https://p1.music.126.net/3.jpg"}},
 {"name":"Song","ar":[{"name":"Band"}],"al":{"name":"LP","picUrl":"http://p2.music.126.net/1.jpg?test"}},
 {"name":"Song","ar":[{"name":"Band"}],"dt":201000,"al":{"name":"Mix","picUrl":"https://p1.music.126.net/2.jpg"}},
 {"name":"Song","ar":[{"name":"Band"}],"al":{"picUrl":"https://p1.music.126.net.example.invalid/a.jpg"}},
 {"name":"Song","ar":[{"name":"Band"}],"al":{"picUrl":"file:///b.jpg"}},
 {"name":"Song","ar":[{"name":"Band"}],"al":{"picUrl":"https://p1.music.126.net:8080/c.jpg"}}
 ]}}`)
	picks := cloudChoices(payload, artRequest{title: "Song", artist: "Band", album: "LP", seconds: 200})
	if len(picks) != 3 || picks[0].id != "https://p2.music.126.net/1.jpg?param=900y900" || picks[1].album != "Mix" {
		t.Fatal(picks)
	}
}
func TestPNGFront(t *testing.T) {
	var buf bytes.Buffer
	if err := png.Encode(&buf, image.NewRGBA(image.Rect(0, 0, 900, 900))); err != nil {
		t.Fatal(err)
	}
	im, b := frontImage(buf.Bytes())
	if im == nil || im.Bounds().Dx() != 900 {
		t.Fatal("PNG cover rejected")
	}
	if _, err := jpeg.Decode(bytes.NewReader(b)); err != nil {
		t.Fatal(err)
	}
	if im, _ = frontImage(buf.Bytes()[:buf.Len()-10]); im != nil {
		t.Fatal("partial image accepted")
	}
}
