package main

import (
	rl "github.com/gen2brain/raylib-go/raylib"
	"strings"
)

// 只编辑本次查询，曲库标签保持原样。
type songQuery struct {
	request  artRequest
	focus    int
	selected bool
}

func newSongQuery(t *track, seconds int) songQuery {
	q := songQuery{request: artRequest{t.artist, t.title, t.album, seconds}}
	if !knownArtist(t.artist) {
		q.request.artist = ""
	}
	return q
}
func (q *songQuery) value() artRequest {
	r := q.request
	r.artist, r.title = cleaned(r.artist), cleaned(r.title)
	return r
}
func (a *player) activeQuery() *songQuery {
	if p := a.findLyrics; p != nil && p.done == nil && len(p.result.choices) == 0 {
		return &p.query
	}
	if p := a.findArt; p != nil && p.done == nil && len(p.result.choices) == 0 {
		return &p.query
	}
	return nil
}
func (q *songQuery) field() *string {
	if q.focus == 1 {
		return &q.request.title
	}
	return &q.request.artist
}
func (q *songQuery) typeText(s string) {
	if q.focus == 0 || s == "" {
		return
	}
	f := q.field()
	if q.selected {
		*f = ""
		q.selected = false
	}
	r := []rune(*f + s)
	*f = string(r[:min(160, len(r))])
}
func (q *songQuery) key(key int32, ctrl bool) {
	if key == rl.KeyTab {
		q.focus = q.focus%2 + 1
		q.selected = true
		return
	}
	if q.focus == 0 {
		return
	}
	f := q.field()
	switch key {
	case rl.KeyA:
		if ctrl {
			q.selected = true
		}
	case rl.KeyV:
		if ctrl {
			q.typeText(cleaned(rl.GetClipboardText()))
		}
	case rl.KeyEnd, rl.KeyRight:
		q.selected = false
	case rl.KeyBackspace, rl.KeyDelete:
		if q.selected {
			*f = ""
		} else if r := []rune(*f); len(r) > 0 {
			*f = string(r[:len(r)-1])
		}
		q.selected = false
	}
}
func (d *display) queryFields(q *songQuery, i *input, x, y, w float32) {
	k := d.k
	for j, label := range []string{"歌名", "艺人"} {
		cy := y + float32(j)*46*k
		hot := i.hit(x+w/2, cy, w, 38*k)
		if hot && i.pressed {
			q.focus = j + 1
			q.selected = true
			i.pressed = false
		}
		focused := q.focus == j+1
		box(x, cy-19*k, w, 38*k, 9*k, alpha(white, .05+.045*flag(hot || focused)))
		rim(x, cy-19*k, w, 38*k, 9*k, alpha(accent, .1+.55*flag(focused)))
		d.text(label, x+12*k, cy, 14*k, 0, 40*k, 500, 0, accent)
		s := []string{q.request.title, q.request.artist}[j]
		col := white
		if s == "" {
			s = []string{"输入歌名", "留空可只搜歌名"}[j]
			col = sub
		} else if focused {
			if q.selected {
				col = accent
			} else {
				s += "|"
			}
		}
		d.text(s, x+60*k, cy, 15*k, 0, w-72*k, 500, 0, col)
	}
}
func (q *songQuery) summary() string {
	r := q.value()
	return strings.TrimSpace(strings.Join([]string{r.title, r.artist}, "    "))
}
