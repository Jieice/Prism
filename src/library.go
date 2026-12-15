package main

import (
	"bytes"
	"context"
	"fmt"
	"github.com/dhowden/tag"
	rl "github.com/gen2brain/raylib-go/raylib"
	"image"
	imagedraw "image/draw"
	_ "image/jpeg"
	_ "image/png"
	"io"
	"io/fs"
	"math"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"sort"
	"strconv"
	"strings"
	"unicode/utf8"
	"unsafe"
)

type track struct {
	album                      string
	indexed, favorite, hasGain bool
	replay                     float64

	loudness                    float64
	measured                    bool
	path, title, artist, format string
	tex                         rl.Texture2D
	tint                        [3]float32
	loading, noCover            bool
	last                        int
}

func gather(paths []string, out chan<- []string) {
	result := make([]string, 0)
	for _, p := range paths {
		if p == "" {
			continue
		}
		if isPlaylist(p) {
			result = append(result, readPlaylist(p)...)
			continue
		}
		filepath.WalkDir(p, func(path string, e fs.DirEntry, err error) error {
			if err != nil || e == nil || e.Type()&os.ModeSymlink != 0 || e.IsDir() {
				return nil
			}
			switch strings.ToLower(filepath.Ext(path)) {
			case ".flac", ".wav", ".mp3", ".ogg":
				abs, err := filepath.Abs(path)
				if err == nil {
					result = append(result, abs)
				}
			}
			if len(result) >= 128 {
				out <- result
				result = nil
			}
			return nil
		})
	}
	out <- result
}
func basic(p string) *track {
	base := filepath.Base(p)
	ext := filepath.Ext(p)
	song := strings.TrimSuffix(base, ext)
	a, b, ok := strings.Cut(song, " - ")
	if !ok {
		a, b = "未知艺人", song
	}
	return &track{path: p, title: b, artist: a, format: strings.ToUpper(ext[1:]), tint: [3]float32{.4, .37, .65}}
}

type artResult struct {
	album   string
	hasGain bool
	replay  float64

	t             *track
	title, artist string
	pixels        *image.RGBA
	tint          [3]float32
}

func cleaned(s string) string {
	s = strings.Join(strings.Fields(s), " ")
	if utf8.RuneCountInString(s) > 160 {
		return string([]rune(s)[:159]) + "…"
	}
	return s
}

const coverLimit = 900

// 按裁成正方形后的有效边长选图，同尺寸保留内嵌封面，专辑通用图只作兜底。
func bestCover(path string, embedded []byte) image.Image {
	base := strings.TrimSuffix(path, filepath.Ext(path))
	type candidate struct {
		data []byte
		side int
	}
	var options []candidate
	add := func(data []byte) {
		cfg, _, err := image.DecodeConfig(bytes.NewReader(data))
		if err == nil && cfg.Width > 0 && cfg.Height > 0 && int64(cfg.Width)*int64(cfg.Height) <= 24000000 {
			options = append(options, candidate{data, min(cfg.Width, cfg.Height, coverLimit)})
		}
	}
	read := func(name string) {
		fi, err := os.Stat(name)
		if err == nil && fi.Mode().IsRegular() && fi.Size() < 16<<20 {
			if data, err := os.ReadFile(name); err == nil {
				add(data)
			}
		}
	}
	decode := func() image.Image {
		slices.SortStableFunc(options, func(a, b candidate) int { return b.side - a.side })
		for _, opt := range options {
			if im, _, err := image.Decode(bytes.NewReader(opt.data)); err == nil {
				return im
			}
		}
		return nil
	}
	if len(embedded) > 0 {
		add(embedded)
	}
	if len(options) > 0 && options[0].side == coverLimit {
		if im := decode(); im != nil {
			return im
		}
		options = nil
	}
	read(base + ".jpg")
	read(base + ".jpeg")
	read(base + ".png")
	if im := decode(); im != nil {
		return im
	}
	for _, name := range []string{"cover.jpg", "folder.jpg", "cover.png", "folder.png"} {
		options = nil
		read(filepath.Join(filepath.Dir(path), name))
		if im := decode(); im != nil {
			return im
		}
	}
	return nil
}

func cover(t *track) (r artResult) {
	r.t = t
	r.tint = [3]float32{.35, .3, .65}
	defer func() { recover() }()
	f, err := os.Open(t.path)
	if err != nil {
		return
	}
	defer f.Close()
	info, _ := f.Stat()
	if info == nil {
		return
	}
	var img []byte
	m, err := tag.ReadFrom(io.NewSectionReader(f, 0, min(info.Size(), 32<<20)))
	if err == nil {
		r.title = cleaned(m.Title())
		r.artist = cleaned(m.Artist())
		r.album = cleaned(m.Album())
		r.replay, r.hasGain = replayGain(m.Raw())
		if pic := m.Picture(); pic != nil {
			img = pic.Data
		}
	}
	src := savedCover(t.path, info)
	if src == nil {
		src = bestCover(t.path, img)
	}
	if src == nil {
		return
	}
	bounds := src.Bounds()
	size := min(bounds.Dx(), bounds.Dy())
	n := min(size, coverLimit)
	dst := image.NewRGBA(image.Rect(0, 0, n, n))
	off := bounds.Min.Add(image.Pt((bounds.Dx()-size)/2, (bounds.Dy()-size)/2))
	full := dst
	if size != n {
		buf, release := coverBuffer(size * size * 4)
		defer release()
		full = &image.RGBA{Pix: buf, Stride: 4 * size, Rect: image.Rect(0, 0, size, size)}
	}
	imagedraw.Draw(full, full.Bounds(), src, off, imagedraw.Src)
	if size != n && !shrinkCover(full.Pix, dst.Pix, size, n) {
		return
	}
	var rgb [3]float32
	var total float32
	for y := 0; y < n; y += 11 {
		for x := 0; x < n; x += 11 {
			c := dst.RGBAAt(x, y)
			a, b, d := float32(c.R)/255, float32(c.G)/255, float32(c.B)/255
			w := .05 + max(a, b, d) - min(a, b, d)
			rgb[0] += a * w
			rgb[1] += b * w
			rgb[2] += d * w
			total += w
		}
	}
	for i := range 3 {
		r.tint[i] = rgb[i] / total
	}
	r.pixels = dst
	return
}
func artQueue(jobs <-chan *track, results chan<- artResult, stop <-chan struct{}) {
	defer close(results)
	for t := range jobs {
		// select 会先求值发送表达式，取消后要在解码之前退出。
		select {
		case <-stop:
			return
		default:
		}
		select {
		case <-stop:
			return
		case results <- cover(t):
		}
	}
}
func upload(p *image.RGBA) rl.Texture2D {
	n := int32(p.Rect.Dx())
	t := rl.LoadTextureFromImage(&rl.Image{Data: unsafe.Pointer(&p.Pix[0]), Width: n, Height: n, Mipmaps: 1, Format: rl.UncompressedR8g8b8a8})
	rl.GenTextureMipmaps(&t)
	rl.SetTextureFilter(t, rl.FilterTrilinear)
	rl.SetTextureWrap(t, rl.WrapClamp)
	return t
}

type syllable struct {
	at     float64
	prefix string
}

type lyric struct {
	sec         float64
	text        string
	translation string
	words       []syllable
}

var wordTime = regexp.MustCompile("<(\\d+):(\\d{1,2}(?:[.][0-9]+)?)>")
var timestamp = regexp.MustCompile("\\[(\\d+):(\\d{1,2}(?:[.][0-9]+)?)\\]")
var shift = regexp.MustCompile("(?i)\\[offset:([+-]?\\d+)\\]")

func lyrics(p string) []lyric {
	path := strings.TrimSuffix(p, filepath.Ext(p)) + ".lrc"
	f, err := os.Open(path)
	if err != nil {
		return nil
	}
	defer f.Close()
	data, _ := io.ReadAll(io.LimitReader(f, 2<<20))
	return parseLyrics(data)
}
func parseLyrics(data []byte) []lyric {
	s := strings.TrimPrefix(string(data), "\ufeff")
	var lines []lyric
	var offset float64
	if m := shift.FindStringSubmatch(s); m != nil {
		offset, _ = strconv.ParseFloat(m[1], 64)
	}
	for _, row := range strings.Split(s, "\n") {
		if len(row) > 4096 {
			continue
		}
		matches := timestamp.FindAllStringSubmatch(row, -1)
		if len(matches) == 0 {
			continue
		}
		raw := timestamp.ReplaceAllString(row, "")
		text := cleaned(wordTime.ReplaceAllString(raw, ""))
		var words []syllable
		for _, m := range wordTime.FindAllStringSubmatchIndex(raw, -1) {
			mm, _ := strconv.Atoi(raw[m[2]:m[3]])
			ss, _ := strconv.ParseFloat(raw[m[4]:m[5]], 64)
			when := float64(mm*60) + ss + offset/1000
			if len(words) > 0 && when < words[len(words)-1].at {
				words = nil
				break
			}
			words = append(words, syllable{when, cleaned(wordTime.ReplaceAllString(raw[:m[0]], ""))})
		}
		if text == "" {
			continue
		}
		for _, m := range matches {
			min, _ := strconv.Atoi(m[1])
			sec, _ := strconv.ParseFloat(m[2], 64)
			lines = append(lines, lyric{sec: float64(60*min) + sec + offset/1000, text: text, words: words})
		}
	}
	sort.SliceStable(lines, func(i, j int) bool { return lines[i].sec < lines[j].sec })
	var result []lyric
	for _, l := range lines {
		if len(result) > 0 && result[len(result)-1].sec == l.sec {
			last := &result[len(result)-1]
			if last.text == l.text && len(last.words) == 0 {
				last.words = l.words
			}
			if last.text != l.text && !strings.Contains("\n"+last.translation+"\n", "\n"+l.text+"\n") && len(last.translation) < 4096 {
				last.translation = strings.TrimSpace(last.translation + "\n" + l.text)
			}
			continue
		}
		result = append(result, l)
	}
	return result
}

const bins = 384

type envelope struct {
	loudness float64
	measured bool
	path     string
	vals     [bins]float32
}

func analyze(ctx context.Context, p string, out chan<- envelope, measure bool) {
	var e envelope
	e.path = p
	s := openAudio(p)
	if s == nil {
		return
	}
	defer s.close()
	buf := make([]float32, 8192)
	var meter *loudnessMeter
	if measure {
		meter = newMeter(s.rate)
	}
	frames := int(s.length * float64(s.rate))
	var count [bins]int
	var sum [bins]float64
	for i := 0; i < frames; {
		if ctx.Err() != nil {
			return
		}
		n := s.read(buf)
		if n == 0 {
			break
		}
		meter.feed(buf[:2*n])
		k := min(bins-1, (i+n/2)*bins/frames)
		var sq float64
		for j := 0; j < 2*n; j += 12 {
			l, r := buf[j], buf[j+1]
			sq += float64(l*l + r*r)
		}
		sum[k] += sq
		count[k] += n
		i += n
	}
	var peak float32 = .00001
	for i := range bins {
		e.vals[i] = float32(math.Pow(sum[i]/float64(max(1, count[i])), .35))
		peak = max(peak, e.vals[i])
	}
	for i := range bins {
		e.vals[i] /= peak
	}
	e.measured = measure
	e.loudness = meter.integrated()
	select {
	case out <- e:
	case <-ctx.Done():
	}
}
func clock(s float64) string { return fmt.Sprintf("%d:%02d", int(s)/60, int(s)%60) }
