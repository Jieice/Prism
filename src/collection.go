package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"github.com/dhowden/tag"
	"io"
	"math"
	"math/rand/v2"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

type extras struct {
	wideView, reversed      bool
	chooser                 *wallChooser
	updates                 updateState
	wallpaper               string
	monitors                [2]monitor
	heldMonitor             monitor
	knobStart, scrub        float32
	advanced, quietRack     bool
	wheelCarry, returnSpeed float32
	queue                   []int
	tagCursor, tagStart     int

	editing  bool
	band     int
	deviceHz int

	mini, media, tray, lastPlay               bool
	caption, lastTitle, lastArtist            string
	miniFade, flip, velocity, drift, armSpeed float32

	favorites                                    map[string]bool
	catalog                                      chan artResult
	indexing, flipped                            bool
	query                                        string
	searching, starred, dirty, options, remember bool
	matches                                      []int
	resumePath, settingsPath                     string
	resumeSec                                    float64
	deadline                                     time.Time
	minutes                                      int
	light                                        int
	balance                                      float32
	freq, q                                      bands
}

func isPlaylist(name string) bool {
	ext := strings.ToLower(filepath.Ext(name))
	return ext == ".m3u8" || ext == ".m3u"
}
func localFile(name string) bool {
	if strings.HasPrefix(filepath.ToSlash(name), "//") || strings.ContainsAny(name, "\x00\r\n") || strings.Contains(name[len(filepath.VolumeName(name)):], ":") {
		return false
	}
	switch strings.ToLower(filepath.Ext(name)) {
	case ".flac", ".mp3", ".wav", ".ogg":
	default:
		return false
	}
	fi, err := os.Lstat(name)
	return err == nil && fi.Mode().IsRegular()
}
func readPlaylist(name string) []string {
	f, err := os.Open(name)
	if err != nil {
		return nil
	}
	defer f.Close()
	var list []string
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		p := strings.TrimSpace(strings.TrimPrefix(sc.Text(), "\ufeff"))
		if p == "" || strings.HasPrefix(p, "#") || strings.HasPrefix(filepath.ToSlash(p), "//") || strings.Contains(p, "://") {
			continue
		}
		if !filepath.IsAbs(p) {
			p = filepath.Join(filepath.Dir(name), p)
		}
		p, err = filepath.Abs(p)
		if err == nil && localFile(p) {
			list = append(list, p)
		}
	}
	return list
}
func exportList(path string, tracks []*track, ids []int) error {
	if !strings.EqualFold(filepath.Ext(path), ".m3u8") {
		return fmt.Errorf("请选择 .m3u8 扩展名")
	}
	var data strings.Builder
	data.WriteString("#EXTM3U\r\n")
	for _, j := range ids {
		p := tracks[j].path
		if r, e := filepath.Rel(filepath.Dir(path), p); e == nil {
			p = r
			if strings.HasPrefix(r, "#") {
				p = ".\\" + p
			}
		}
		data.WriteString(p + "\r\n")
	}
	return atomicWrite(path, []byte(data.String()))
}
func atomicWrite(path string, data []byte) error {
	f, e := os.CreateTemp(filepath.Dir(path), ".prism-*")
	if e != nil {
		return e
	}
	defer os.Remove(f.Name())
	_, e = f.Write(data)
	err := f.Close()
	if e != nil {
		return e
	}
	if err != nil {
		return err
	}
	return os.Rename(f.Name(), path)
}
func replayGain(raw map[string]any) (float64, bool) {
	for key, v := range raw {
		if txt, ok := v.(*tag.Comm); ok {
			key = txt.Description
			v = txt.Text
		}
		if !strings.EqualFold(key, "replaygain_track_gain") {
			continue
		}
		fields := strings.Fields(fmt.Sprint(v))
		if len(fields) == 0 {
			continue
		}
		db, e := strconv.ParseFloat(fields[0], 64)
		if e == nil && !math.IsInf(db, 0) && !math.IsNaN(db) {
			return min(0, db), true
		}
	}
	return 0, false
}
func metadata(t *track) (r artResult) {
	r.t = t
	defer func() { recover() }()
	f, e := os.Open(t.path)
	if e != nil {
		return
	}
	defer f.Close()
	fi, e := f.Stat()
	if e != nil {
		return
	}
	m, e := tag.ReadFrom(io.NewSectionReader(f, 0, min(fi.Size(), 32<<20)))
	if e == nil {
		r.album = cleaned(m.Album())
		r.title = cleaned(m.Title())
		r.artist = cleaned(m.Artist())
		r.replay, r.hasGain = replayGain(m.Raw())
	}
	return
}
func (a *player) assignTags(r artResult) {
	t := r.t
	t.album, t.indexed, t.hasGain, t.replay = r.album, true, r.hasGain, r.replay
	if r.title != "" {
		t.title = r.title
	}
	if r.artist != "" {
		t.artist = r.artist
	}
	a.dirty = true
	if a.current() == t && r.hasGain && a.normalize {
		a.applyLevel()
	}
}
func (a *player) indexTags() {
	for range 16 {
		select {
		case r := <-a.catalog:
			if r.t == nil {
				a.indexing = false
			} else {
				a.assignTags(r)
			}
		default:
			goto done
		}
	}
done:
	if a.sleeping || a.indexing || !(a.searching && a.list || a.flipped) {
		return
	}
	var pending []*track
	a.tagStart = a.tagCursor
	for a.tagCursor < len(a.tracks) {
		t := a.tracks[a.tagCursor]
		a.tagCursor++
		if !t.indexed {
			pending = append(pending, t)
			if len(pending) == 16 {
				break
			}
		}
	}
	if len(pending) == 0 {
		return
	}
	a.indexing = true
	stop, catalog := a.stopArt, a.catalog
	go func() {
		for _, t := range pending {
			select {
			case <-stop:
				return
			default:
			}
			select {
			case <-stop:
				return
			case catalog <- metadata(t):
			}
		}
		select {
		case <-stop:
		case catalog <- artResult{}:
		}
	}()
}
func (a *player) favorite(t *track) {
	if t == nil {
		return
	}
	t.favorite = !t.favorite
	k := strings.ToLower(t.path)
	if t.favorite {
		a.favorites[k] = true
	} else {
		delete(a.favorites, k)
	}
	a.dirty = true
}
func (a *player) filtered() []int {
	if a.dirty || a.matches == nil {
		a.matches = a.matches[:0]
		q := strings.ToLower(strings.TrimSpace(a.query))
		for j, t := range a.tracks {
			if a.starred && !t.favorite {
				continue
			}
			if q == "" || strings.Contains(strings.ToLower(t.title+" "+t.artist+" "+t.album+" "+filepath.Base(t.path)), q) {
				a.matches = append(a.matches, j)
			}
		}
		a.dirty = false
	}
	return a.matches
}

type preferences struct {
	Layout                                   string
	Wallpaper                                string
	Advanced, QuietRack, Reversed            bool
	Version                                  int
	Remember                                 bool
	Volume                                   float32
	Muted, EQ, Normalize, Shuffle, Exclusive bool
	Gains, Frequency, Q                      bands
	Balance                                  float32
	Mode, Language, Delay, Light             int
	Track                                    string
	Position                                 float64
	Favorites                                []string
}

func (a *player) loadPrefs(path string) {
	a.settingsPath = path
	f, e := os.Open(path)
	if e != nil {
		return
	}
	defer f.Close()
	var p preferences
	if json.NewDecoder(io.LimitReader(f, 8<<20)).Decode(&p) != nil || p.Version != 1 {
		a.settingsPath = ""
		return
	}
	if !p.Remember {
		return
	}
	a.remember = true
	a.reverseChannels(p.Reversed)
	a.advanced, a.quietRack = p.Advanced, p.QuietRack
	a.wideView = p.Layout != "room"
	if a.wideView && validWallpaper(p.Wallpaper) {
		a.wallpaper = p.Wallpaper
	}
	a.vol = clamp(p.Volume, 0, 1)
	a.muted = p.Muted
	a.normalize = p.Normalize
	a.shuffle = p.Shuffle
	a.exclusive = p.Exclusive
	a.language = min(2, max(0, p.Language))
	a.mode = min(2, max(0, p.Mode))
	a.light = min(2, max(0, p.Light))
	a.delay = min(30000, max(-30000, p.Delay))
	a.balance = clamp(p.Balance, -1, 1)
	for j := range p.Gains {
		a.eq.gains[j] = clamp(p.Gains[j], -6, 6)
		if p.Frequency[j] > 0 {
			a.freq[j] = clamp(p.Frequency[j], 20, 20000)
		}
		if p.Q[j] > 0 {
			a.q[j] = clamp(p.Q[j], .2, 10)
		}
	}
	a.eq.on = p.EQ
	for _, name := range p.Favorites {
		a.favorites[strings.ToLower(name)] = true
	}
	volume(a.audibleVolume())
	if filepath.IsAbs(p.Track) && localFile(p.Track) {
		a.resumePath = p.Track
		a.resumeSec = p.Position
	}
}
func (a *player) savePrefs(on bool) error {
	if a.settingsPath == "" {
		return fmt.Errorf("无法识别已有的 Prism.json")
	}
	p := preferences{Version: 1, Remember: on}
	if on {
		p.Volume = a.vol
		p.Muted = a.muted
		p.EQ = a.eq.on
		p.Normalize = a.normalize
		p.Shuffle = a.shuffle
		p.Exclusive = a.exclusive
		p.Gains = a.eq.gains
		p.Frequency = a.freq
		p.Q = a.q
		p.Balance = a.balance
		p.Mode = a.mode
		p.Language = a.language
		p.Delay = a.delay
		p.Light = a.light
		p.Layout = "room"
		if a.wideView {
			p.Layout = "wide"
			p.Wallpaper = a.wallpaper
		}
		p.Reversed = a.reversed
		p.Advanced, p.QuietRack = a.advanced, a.quietRack
		if t := a.current(); t != nil {
			p.Track = t.path
			p.Position, _ = a.position()
		}
		for key := range a.favorites {
			p.Favorites = append(p.Favorites, key)
		}
	}
	data, e := json.MarshalIndent(p, "", "  ")
	if e != nil {
		return e
	}
	return atomicWrite(a.settingsPath, data)
}
func (a *player) sleepGain() float32 {
	if a.deadline.IsZero() {
		return 1
	}
	return clamp(float32(time.Until(a.deadline).Seconds()/15), 0, 1)
}
func (a *player) setTimer(minutes int) {
	a.minutes = minutes
	a.deadline = time.Time{}
	if minutes > 0 {
		a.deadline = time.Now().Add(time.Duration(minutes) * time.Minute)
	}
	volume(a.audibleVolume() * a.sleepGain())
}
func (a *player) timerTick(now time.Time) {
	if a.deadline.IsZero() {
		return
	}
	if !now.Before(a.deadline) {
		if a.playing {
			a.toggle()
		}
		a.setTimer(0)
		a.notice("已定时暂停")
	} else if a.deadline.Sub(now) <= 15*time.Second {
		volume(a.audibleVolume() * a.sleepGain())
	}
}

func (a *player) order(ids []int) {
	a.syncSong(true)
	a.history = nil
	a.queue = append(a.queue[:0], ids...)
}
func (a *player) neighbor(dir int, auto bool) (int, bool) {
	if auto && a.mode == 2 {
		return a.at, true
	}
	if dir < 0 && a.shuffle && len(a.history) > 0 {
		return a.history[len(a.history)-1], true
	}
	n := len(a.tracks)
	at := a.at
	sub := len(a.queue) > 0
	if sub {
		n = len(a.queue)
		at = -1
		for i, id := range a.queue {
			if id == a.at {
				at = i
				break
			}
		}
	}
	if n == 0 {
		return 0, false
	}
	if auto && a.mode == 1 && !a.shuffle && at == n-1 {
		return 0, false
	}
	if a.shuffle && n > 1 {
		dir = 1 + rand.IntN(n-1)
	}
	idx := wrap(at+dir, n)
	if sub {
		idx = a.queue[idx]
	}
	return idx, true
}
func (a *player) playResult(ids []int, j int) {
	if a.starred || a.query != "" {
		a.order(ids)
	} else {
		a.order(nil)
	}
	a.manualTrack(j, 0, true)
	a.list = false
	a.searching = false
}
