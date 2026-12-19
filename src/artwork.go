package main

/*
#include <windows.h>
#include <winhttp.h>
// Redirect destinations are checked by the caller before starting a new request.
static int fetchHTTPS(const wchar_t *domain,const wchar_t *path,void *out,DWORD limit,wchar_t *next) {
 HINTERNET s=WinHttpOpen(L"Prism/2.4.6 (https://github.com/Jieice/Prism)",WINHTTP_ACCESS_TYPE_AUTOMATIC_PROXY,NULL,NULL,0),h=NULL,r=NULL;
 int result=0;
 if(!s)return 0;
 WinHttpSetTimeouts(s,5000,5000,5000,10000);
 h=WinHttpConnect(s,domain,INTERNET_DEFAULT_HTTPS_PORT,0);
 if(!h)goto end;
 r=WinHttpOpenRequest(h,L"GET",path,NULL,NULL,NULL,WINHTTP_FLAG_SECURE|WINHTTP_FLAG_ESCAPE_DISABLE);
 if(!r)goto end;
 DWORD policy=WINHTTP_OPTION_REDIRECT_POLICY_NEVER,code=0,n=sizeof(code),used=0;
 if(!WinHttpSetOption(r,WINHTTP_OPTION_REDIRECT_POLICY,&policy,sizeof(policy)) || !WinHttpSendRequest(r,NULL,0,NULL,0,0,0)||!WinHttpReceiveResponse(r,NULL))goto end;
 if(!WinHttpQueryHeaders(r,WINHTTP_QUERY_STATUS_CODE|WINHTTP_QUERY_FLAG_NUMBER,NULL,&code,&n,NULL))goto end;
 if(code>=300 && code<400){
    n=4096*sizeof(wchar_t);
    if(WinHttpQueryHeaders(r,WINHTTP_QUERY_LOCATION,NULL,next,&n,NULL))result=-1;
 }else if(code==429||code==503)result=-2;
 else if(code==200){
    while(used<limit && WinHttpReadData(r,(char*)out+used,limit-used,&n)){
        if(!n){result=used;break;}
        used+=n;
    }
 }
end:
 if(r)WinHttpCloseHandle(r);
 if(h)WinHttpCloseHandle(h);
 WinHttpCloseHandle(s);
 return result;
}
*/
import "C"
import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"image"
	imagedraw "image/draw"
	"image/jpeg"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"sync"
	"syscall"
	"time"
	"unsafe"
)

func httpsGet(u *url.URL, buf []byte) (int, string) {
	var next [4096]uint16
	n := int(C.fetchHTTPS((*C.wchar_t)(unsafe.Pointer(wide(u.Hostname()))), (*C.wchar_t)(unsafe.Pointer(wide(u.RequestURI()))), unsafe.Pointer(&buf[0]), C.DWORD(len(buf)), (*C.wchar_t)(unsafe.Pointer(&next[0]))))
	return n, syscall.UTF16ToString(next[:])
}

var coverDir = func() string {
	exe, err := os.Executable()
	if err != nil {
		return ""
	}
	return filepath.Join(filepath.Dir(exe), "Prism.covers")
}()

func coverFile(path string, info os.FileInfo) string {
	id := fmt.Sprintf("%s\x00%d\x00%d", strings.ToLower(filepath.Clean(path)), info.Size(), info.ModTime().UnixNano())
	return filepath.Join(coverDir, fmt.Sprintf("%x.jpg", sha256.Sum256([]byte(id))))
}

func savedCover(path string, info os.FileInfo) image.Image {
	if coverDir == "" {
		return nil
	}
	name := coverFile(path, info)
	fi, err := os.Lstat(name)
	if err != nil || !fi.Mode().IsRegular() || fi.Size() > 2<<20 {
		return nil
	}
	b, err := os.ReadFile(name)
	if err != nil {
		return nil
	}
	return decodeFront(b)
}
func decodeFront(b []byte) image.Image {
	cfg, format, err := image.DecodeConfig(bytes.NewReader(b))
	if err != nil || (format != "jpeg" && format != "png") || min(cfg.Width, cfg.Height) < 1 || max(cfg.Width, cfg.Height) > 1200 {
		return nil
	}
	im, _, err := image.Decode(bytes.NewReader(b))
	if err != nil {
		return nil
	}
	return im
}

// 部分 .jpg 地址实际返回 PNG，按内容解码并统一为本地缓存使用的 JPEG。
func frontImage(data []byte) (image.Image, []byte) {
	im := decodeFront(data)
	if im == nil {
		return nil, nil
	}
	if !bytes.HasPrefix(data, []byte{0xff, 0xd8}) {
		var buf bytes.Buffer
		if jpeg.Encode(&buf, im, &jpeg.Options{Quality: 92}) != nil || buf.Len() > 2<<20 {
			return nil, nil
		}
		data = buf.Bytes()
	}
	return im, data
}
func storeFront(name string, b []byte) error {
	if err := os.MkdirAll(filepath.Dir(name), 0700); err != nil {
		return err
	}
	f, err := os.CreateTemp(filepath.Dir(name), ".front-*")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	_, err = f.Write(b)
	closeErr := f.Close()
	if err != nil {
		return err
	}
	if closeErr != nil {
		return closeErr
	}
	return os.Rename(f.Name(), name)
}

var archiveHost = regexp.MustCompile(`^([a-z0-9-]+\.)*archive\.org$`)
var cloudImageHost = regexp.MustCompile(`^p[0-9]+\.music\.126\.net$`)
var groupID = regexp.MustCompile(`^[a-f0-9]{8}(-[a-f0-9]{4}){3}-[a-f0-9]{12}$`)
var mbGate sync.Mutex
var nextQuery time.Time
var artRequests = make(chan struct{}, 2)

func fetchArtwork(ctx context.Context, link string, search bool) ([]byte, bool) {
	select {
	case artRequests <- struct{}{}:
		defer func() { <-artRequests }()
	case <-ctx.Done():
		return nil, false
	}
	limit := 2 << 20
	if search {
		limit = 512 << 10
	}
	if search && strings.HasPrefix(link, "https://musicbrainz.org/") {
		mbGate.Lock()
		defer mbGate.Unlock()
		if delay := time.Until(nextQuery); delay > 0 {
			select {
			case <-ctx.Done():
				return nil, false
			case <-time.After(delay):
			}
		}
		nextQuery = time.Now().Add(time.Second)
	}
	buf := make([]byte, limit+1)
	for hop := 0; hop < 5 && ctx.Err() == nil; hop++ {
		u, err := url.Parse(link)
		if err != nil || u.Scheme != "https" || u.User != nil || u.Port() != "" {
			break
		}
		host := u.Hostname()
		if search {
			allowed := host == "musicbrainz.org" && u.Path == "/ws/2/recording/" ||
				host == "music.163.com" && (u.Path == "/api/cloudsearch/pc" || u.Path == "/api/song/lyric") ||
				host == "lrclib.net" && u.Path == "/api/search"
			if hop > 0 || !allowed {
				break
			}
		} else if host != "coverartarchive.org" && !archiveHost.MatchString(host) && !cloudImageHost.MatchString(host) {
			break
		}
		n, next := httpsGet(u, buf)
		if n == -1 {
			link = next
			continue
		}
		if n > 0 {
			return bytes.Clone(buf[:n]), false
		}
		return nil, n == -2
	}
	return nil, false
}

type artChoice struct {
	artist, title, album, id string
	score                    int
	seconds                  int
}
type artRequest struct {
	artist, title, album string
	seconds              int
}
type artReply struct {
	choices []artChoice
	index   int
	busy    bool
	data    []byte
	preview *image.RGBA
	message string
}

func queryText(s string) string {
	return strings.NewReplacer("\\", "\\\\", "\"", "\\\"").Replace(cleaned(s))
}

func lookupFront(ctx context.Context, q artRequest) artReply {
	songs, message := searchCloud(ctx, q)
	var cloud artReply
	if picks := cloudCovers(songs); len(picks) > 0 {
		cloud = firstFront(ctx, picks)
		if cloud.preview != nil {
			return cloud
		}
	}
	if ctx.Err() != nil {
		return artReply{message: lookupTimeout}
	}
	r := archiveFront(ctx, q)
	if ctx.Err() != nil {
		return artReply{message: lookupTimeout}
	}
	if r.preview == nil && len(r.choices) == 0 {
		if len(cloud.choices) > 0 {
			return cloud
		}
		if message != "" {
			r.message = message + "，备用库也未取得图片"
		}
	}
	return r
}
func archiveFront(ctx context.Context, q artRequest) artReply {
	query := `recording:"` + queryText(q.title) + `"`
	if knownArtist(q.artist) {
		query += ` AND artist:"` + queryText(q.artist) + `"`
	}
	query += ` AND status:official`
	if q.album == "" && !strings.Contains(strings.ToLower(q.title), "live") && !strings.Contains(q.title, "现场") {
		query += " AND -secondarytype:Compilation AND -secondarytype:Live"
	}
	link := "https://musicbrainz.org/ws/2/recording/?query=" + strings.ReplaceAll(url.QueryEscape(query), "+", "%20") + "&fmt=json&limit=15"
	b, busy := fetchArtwork(ctx, link, true)
	if busy {
		return artReply{message: "网易云未命中，MusicBrainz 暂时限流"}
	}
	if len(b) == 0 {
		return artReply{message: "连接 MusicBrainz 失败，请稍后重试"}
	}
	picks := rankArtwork(b, q)
	if len(picks) == 0 {
		return artReply{message: "没有合适的专辑，请核对歌曲信息"}
	}
	return firstFront(ctx, picks)
}
func rankArtwork(b []byte, q artRequest) []artChoice {
	var response struct {
		Recordings []struct {
			Title    string
			Length   int
			Credit   []struct{ Name string } `json:"artist-credit"`
			Releases []struct {
				Title  string
				Credit []struct{ Name string } `json:"artist-credit"`
				Group  struct {
					ID    string
					Kind  string   `json:"primary-type"`
					Other []string `json:"secondary-types"`
				} `json:"release-group"`
			}
		}
	}
	if json.Unmarshal(b, &response) != nil {
		return nil
	}
	var out []artChoice
	for _, r := range response.Recordings {
		if len(r.Credit) == 0 || !musicEqual(r.Title, q.title) {
			continue
		}
		artist := cleaned(r.Credit[0].Name)
		for _, rel := range r.Releases {
			g := rel.Group
			if !groupID.MatchString(g.ID) {
				continue
			}
			c := artChoice{artist: artist, title: cleaned(r.Title), album: cleaned(rel.Title), seconds: r.Length / 1000, id: g.ID}
			if musicArtistMatch(q.artist, artist) {
				c.score += 16
			}
			if musicEqual(c.album, q.album) {
				c.score += 64
			}
			// 同一次录音常被收进合辑，优先展示歌手自己的专辑。
			if len(rel.Credit) > 0 && strings.EqualFold(cleaned(rel.Credit[0].Name), artist) {
				c.score += 12
			}
			if g.Kind == "Album" {
				c.score += 2
			}
			if len(g.Other) == 0 {
				c.score += 4
			}
			if c.seconds > 0 && q.seconds > 0 && absInt(c.seconds-q.seconds) <= 3 {
				c.score += 8
			}
			out = append(out, c)
		}
	}
	slices.SortStableFunc(out, func(a, b artChoice) int { return b.score - a.score })
	unique := out[:0]
	seen := map[string]bool{}
	for _, c := range out {
		if !seen[c.id] {
			seen[c.id] = true
			unique = append(unique, c)
		}
	}
	return unique
}

// 跳过无图发行版，同时保留手动浏览其余候选的顺序。
func firstFront(ctx context.Context, picks []artChoice) artReply {
	var r artReply
	for i := 0; i < min(len(picks), 6) && ctx.Err() == nil; i++ {
		r = getFront(ctx, picks, i)
		if r.preview != nil || r.busy {
			return r
		}
	}
	r.choices = picks
	return r
}
func getFront(ctx context.Context, picks []artChoice, index int) artReply {
	link := picks[index].id
	if groupID.MatchString(link) {
		link = "https://coverartarchive.org/release-group/" + link + "/front-500"
	}
	b, busy := fetchArtwork(ctx, link, false)
	reply := artReply{choices: picks, index: index, busy: busy}
	if ctx.Err() != nil {
		reply.message = lookupTimeout
		return reply
	}
	if busy {
		reply.message = "图片服务繁忙，请稍后重试"
		return reply
	}
	src, data := frontImage(b)
	if src == nil {
		reply.message = "这版封面暂不可用，请稍后重试"
		return reply
	}
	box := src.Bounds()
	n := min(box.Dx(), box.Dy())
	reply.preview = image.NewRGBA(image.Rect(0, 0, n, n))
	imagedraw.Draw(reply.preview, reply.preview.Bounds(), src, box.Min.Add(image.Pt((box.Dx()-n)/2, (box.Dy()-n)/2)), imagedraw.Src)
	reply.data = data
	return reply
}
