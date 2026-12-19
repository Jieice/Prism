package main

import (
	"context"
	"encoding/json"
	"net/url"
	"regexp"
	"slices"
	"strings"
	"unicode"
)

const lookupTimeout = "查找超时，请重试"

func musicKey(s string) string {
	var b strings.Builder
	for _, r := range strings.ToLower(s) {
		if unicode.IsLetter(r) || unicode.IsDigit(r) || unicode.IsMark(r) {
			b.WriteRune(r)
		}
	}
	return b.String()
}
func musicEqual(a, b string) bool {
	ka, kb := musicKey(a), musicKey(b)
	if ka == "" {
		return cleaned(a) != "" && cleaned(a) == cleaned(b)
	}
	return ka == kb
}

var artistSeparator = regexp.MustCompile(`(?i)\s*(?:[,，、;；/&＆]|\s+(?:ft|feat)\.?\s+)\s*`)
var titleSuffix = regexp.MustCompile(`^(.+?)\s*[(（]([^()（）]+)[)）]$`)

func knownArtist(name string) bool { return name != "" && name != "未知艺人" }
func artistListMatch(query, candidate string) bool {
	if !knownArtist(query) {
		return true
	}
	if !knownArtist(candidate) {
		return false
	}
	if musicEqual(query, candidate) {
		return true
	}
	for _, name := range artistSeparator.Split(candidate, -1) {
		if musicArtistMatch(query, name) {
			return true
		}
	}
	return false
}
func musicArtistMatch(query, candidate string) bool {
	if !knownArtist(query) || musicEqual(query, candidate) {
		return true
	}
	for _, artist := range artistSeparator.Split(query, -1) {
		if musicEqual(artist, candidate) {
			return true
		}
	}
	return false
}

// 只在括号内容确实是曲库别名时合并，保留 Live 等版本信息。
func musicTitleMatch(query, title string, aliases ...string) bool {
	if musicEqual(query, title) {
		return true
	}
	parts := titleSuffix.FindStringSubmatch(query)
	for _, alias := range aliases {
		if musicEqual(query, alias) {
			return true
		}
		if parts != nil && (musicEqual(parts[1], title) && musicEqual(parts[2], alias) || musicEqual(parts[1], alias) && musicEqual(parts[2], title)) {
			return true
		}
	}
	return false
}

type songMatch struct {
	id                   int
	artist, title, album string
	seconds, score       int
	picture, synced      string
}

func (s *songMatch) rank(q artRequest) {
	if musicEqual(q.album, s.album) {
		s.score += 64
	}
	if q.seconds > 0 && s.seconds > 0 {
		delta := absInt(q.seconds - s.seconds)
		if delta <= 3 {
			s.score += 8
		} else if delta <= 10 {
			s.score += 2
		}
	}
}
func rankSongs(matches []songMatch) {
	slices.SortStableFunc(matches, func(a, b songMatch) int { return b.score - a.score })
}

type cloudArtist struct {
	Name             string
	Alias, Alia, Tns []string
}

func (a cloudArtist) matches(query string) bool {
	if musicArtistMatch(query, a.Name) {
		return true
	}
	for _, aliases := range [][]string{a.Alias, a.Alia, a.Tns} {
		for _, alias := range aliases {
			if musicArtistMatch(query, alias) {
				return true
			}
		}
	}
	return false
}
func matchCloud(data []byte, q artRequest) ([]songMatch, string) {
	var reply struct {
		Code   int
		Result *struct {
			Songs []struct {
				ID               int
				Name             string
				Alias, Alia, Tns []string
				Ar               []cloudArtist
				Al               struct{ Name, PicURL string }
				DT               int
			}
		}
	}
	if json.Unmarshal(data, &reply) != nil || reply.Code != 0 && reply.Code != 200 || reply.Result == nil {
		return nil, "网易云返回异常"
	}
	var out []songMatch
	for _, song := range reply.Result.Songs {
		aliases := append(append(song.Alias, song.Alia...), song.Tns...)
		if len(song.Ar) == 0 || !musicTitleMatch(q.title, song.Name, aliases...) {
			continue
		}
		c := songMatch{id: song.ID, title: cleaned(song.Name), album: cleaned(song.Al.Name), seconds: song.DT / 1000, picture: song.Al.PicURL}
		for _, artist := range song.Ar {
			if artist.matches(q.artist) {
				c.artist = cleaned(artist.Name)
				break
			}
		}
		if c.artist == "" {
			continue
		}
		c.rank(q)
		out = append(out, c)
	}
	rankSongs(out)
	return out, ""
}
func searchCloud(ctx context.Context, q artRequest) ([]songMatch, string) {
	term := q.title
	if knownArtist(q.artist) {
		term = q.artist + " " + term
	}
	songs, msg := searchTerm(ctx, term, q)
	if msg != "" || len(songs) > 0 || ctx.Err() != nil {
		return songs, msg
	}
	// 合唱名单或附加译名可能影响召回，简化检索词后仍按原始信息核对版本。
	short := q.title
	if parts := titleSuffix.FindStringSubmatch(q.title); parts != nil {
		short = strings.TrimSpace(parts[1])
	}
	if term != short {
		return searchTerm(ctx, short, q)
	}
	return songs, msg
}
func searchTerm(ctx context.Context, term string, q artRequest) ([]songMatch, string) {
	link := "https://music.163.com/api/cloudsearch/pc?s=" + strings.ReplaceAll(url.QueryEscape(term), "+", "%20") + "&type=1&limit=12&offset=0"
	data, busy := fetchArtwork(ctx, link, true)
	if ctx.Err() != nil {
		return nil, lookupTimeout
	}
	if busy {
		return nil, "网易云暂时限流"
	}
	if len(data) == 0 {
		return nil, "连接网易云失败"
	}
	return matchCloud(data, q)
}
func cloudCovers(songs []songMatch) []artChoice {
	var out []artChoice
	seen := map[string]bool{}
	for _, s := range songs {
		u, err := url.Parse(s.picture)
		if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.User != nil || u.Port() != "" || !cloudImageHost.MatchString(u.Hostname()) || u.Path == "" || seen[u.Path] {
			continue
		}
		seen[u.Path] = true
		u.Scheme = "https"
		u.RawQuery = "param=900y900"
		u.Fragment = ""
		out = append(out, artChoice{title: s.title, artist: s.artist, album: s.album, seconds: s.seconds, score: s.score, id: u.String()})
	}
	return out
}
func cloudLyrics(songs []songMatch) []songMatch {
	seen := map[int]bool{}
	out := make([]songMatch, 0, len(songs))
	for _, s := range songs {
		if s.id > 0 && !seen[s.id] {
			out = append(out, s)
			seen[s.id] = true
		}
	}
	return out
}
