package main

/*
#cgo LDFLAGS: -lwinhttp
#include <windows.h>
#include <winhttp.h>
// Only the confirmed in-memory clip may leave the app. Never follow a redirect with its body.
static int lookup(const void *data, DWORD size, char *out, DWORD maxSize) {
    HINTERNET session=WinHttpOpen(L"Prism/2.4",WINHTTP_ACCESS_TYPE_AUTOMATIC_PROXY,NULL,NULL,0), host=NULL,req=NULL;
    int result=0;
    if (!session) return 0;
    WinHttpSetTimeouts(session,5000,5000,10000,15000);
    host=WinHttpConnect(session,L"api.audd.io",INTERNET_DEFAULT_HTTPS_PORT,0);
    if (!host) goto done;
    req=WinHttpOpenRequest(host,L"POST",L"/",NULL,NULL,NULL,WINHTTP_FLAG_SECURE);
    DWORD policy=WINHTTP_OPTION_REDIRECT_POLICY_NEVER;
    if (!req || !WinHttpSetOption(req,WINHTTP_OPTION_REDIRECT_POLICY,&policy,sizeof(policy))) goto done;
    if (!WinHttpSendRequest(req,L"Content-Type: multipart/form-data; boundary=PrismAudioClip2B9A84",(DWORD)-1,(void*)data,size,size,0) || !WinHttpReceiveResponse(req,NULL)) goto done;
    DWORD code=0,n=sizeof(code),total=0;
    if (!WinHttpQueryHeaders(req,WINHTTP_QUERY_STATUS_CODE|WINHTTP_QUERY_FLAG_NUMBER,NULL,&code,&n,NULL)) goto done;
    if(code==429 || code==401 || code==403 || code>=500){result=-(int)code;goto done;}
    if(code!=200) goto done;
    while(total<maxSize){
        if(!WinHttpReadData(req,out+total,maxSize-total,&n))goto done;
        if(!n){result=(int)total;break;}
        total+=n;
    }
done:
    if(req)WinHttpCloseHandle(req);
    if(host)WinHttpCloseHandle(host);
    WinHttpCloseHandle(session);
    return result;
}
*/
import "C"
import (
	"encoding/binary"
	"encoding/json"
	"fmt"
	rl "github.com/gen2brain/raylib-go/raylib"
	"os"
	"strings"
	"time"
	"unsafe"
)

const clipSeconds = 12
const quotaMessage = "识曲额度已用完，请稍后再试或设置 AUDD_API_TOKEN"

type recognitionReply struct {
	result string
	clip   []byte
}

type identification struct {
	device     endpoint
	system     bool
	stop       chan struct{}
	original   string
	clip       []byte
	track      *track
	start, end float64
	done       chan recognitionReply
	result     string
}

func (a *player) askRecognition(pos float64) {
	if a.pending != nil {
		a.notice("上一次识曲还在进行中")
		return
	}
	if a.identify != nil || a.listening != nil || a.mini || a.song == nil || a.current() == nil {
		return
	}
	dur := a.song.length
	start := max(0, min(pos, dur-clipSeconds))
	a.identify = &identification{track: a.current(), start: start, end: min(dur, start+clipSeconds)}
	a.options = false
	a.cancelDrag()
}
func (a *player) confirmRecognition() {
	q := a.identify
	if q == nil || q.done != nil || a.pending != nil || a.listening != nil || (q.system && len(q.clip) == 0) || (!q.system && (q.track == nil || q.track != a.current())) {
		return
	}
	ch := make(chan recognitionReply, 1)
	q.done = ch
	a.pending = ch
	clip := q.clip
	q.clip = nil
	var path string
	if !q.system {
		path = q.track.path
	}
	start := q.start
	go func() {
		if path != "" {
			clip = clipWAV(path, start)
		}
		ch <- identifyClip(clip, recognizeWAV)
	}()
}
func (a *player) pollRecognition() bool {
	if q := a.identify; q != nil && (!q.system && q.track != a.current() || a.mini || a.tray) {
		a.dismissRecognition()
	}
	if a.finishListening() {
		return true
	}
	select {
	case reply := <-a.pending:
		result := reply.result
		if q := a.identify; q != nil && q.done == a.pending {
			q.result = result
			q.clip = reply.clip
			if q.stop != nil && q.original != noMatch && result == noMatch {
				q.result = q.original + "（加强未命中）"
			}
		} else {
			clear(reply.clip)
		}
		a.pending = nil
		return true
	default:
		return false
	}
}

// 用单独的音源解码，不改变播放指针，也不保留原文件的标签或文件名。
func clipWAV(path string, start float64) []byte {
	s := openAudio(path)
	if s == nil {
		return nil
	}
	defer s.close()
	if start > 0 && !s.seek(start) {
		return nil
	}
	// 对高采样率按整数倍合并，限制单次上传和临时缓冲。
	stride := (s.rate + 47999) / 48000
	rate := s.rate / stride
	buf := make([]float32, 8192)
	defer clear(buf)
	samples := make([]int16, 0, 2*clipSeconds*rate)
	defer clear(samples[:cap(samples)])
	var sumL, sumR float32
	count := 0
	for left := clipSeconds * rate * stride; left > 0; {
		n := s.read(buf[:min(2*left, len(buf))])
		if n == 0 {
			break
		}
		left -= n
		for i := range n {
			sumL += buf[2*i]
			sumR += buf[2*i+1]
			count++
			if count == stride {
				samples = append(samples, int16(clamp(sumL/float32(stride), -1, 1)*32767), int16(clamp(sumR/float32(stride), -1, 1)*32767))
				sumL, sumR = 0, 0
				count = 0
			}
		}
	}
	return monoWAV(samples, rate)
}

// 如果两声道相加后的能量比两个原声道都低，就选整段能量较高的一侧，避免反相抵消。
func monoWAV(stereo []int16, rate int) []byte {
	if len(stereo) == 0 {
		return nil
	}
	var left, right, sum int64
	for i := 0; i < len(stereo); i += 2 {
		l, r := int64(stereo[i]), int64(stereo[i+1])
		left += l * l
		right += r * r
		sum += (l + r) * (l + r)
	}
	wav := make([]byte, 44, len(stereo)+44)
	for i := 0; i < len(stereo); i += 2 {
		v := (int(stereo[i]) + int(stereo[i+1])) / 2
		if sum < min(left, right) {
			if left >= right {
				v = int(stereo[i])
			} else {
				v = int(stereo[i+1])
			}
		}
		wav = binary.LittleEndian.AppendUint16(wav, uint16(v))
	}
	return wavHeader(wav, rate)
}
func wavHeader(wav []byte, rate int) []byte {
	copy(wav, "RIFF")
	copy(wav[8:], "WAVEfmt ")
	copy(wav[36:], "data")
	put := func(i, num int) { binary.LittleEndian.PutUint32(wav[i:], uint32(num)) }
	put(4, len(wav)-8)
	put(16, 16)
	put(20, 1|1<<16)
	put(24, rate)
	put(28, rate*2)
	put(32, 2|16<<16)
	put(40, len(wav)-44)
	return wav
}
func identifyClip(wav []byte, lookup func([]byte) string) recognitionReply {
	if len(wav) == 0 {
		return recognitionReply{result: "音频片段读取失败"}
	}
	prepared := prepareExcerpt(wav)
	clear(wav)
	if len(prepared) == 0 {
		return recognitionReply{result: "这段音频几乎无声，请换一段再试"}
	}
	result := lookup(prepared)
	if !retryable(result) {
		clear(prepared)
		prepared = nil
	}
	return recognitionReply{result: result, clip: prepared}
}
func recognizeWAV(clip []byte) string {
	if clip == nil {
		return "音频片段读取失败"
	}
	token := strings.TrimSpace(os.Getenv("AUDD_API_TOKEN"))
	if token == "" {
		token = "test"
	}
	if strings.ContainsAny(token, "\r\n") {
		return "请检查 AUDD_API_TOKEN"
	}
	const split = "--PrismAudioClip2B9A84"
	header := split + "\r\nContent-Disposition: form-data; name=\"api_token\"\r\n\r\n" + token + "\r\n" + split + "\r\nContent-Disposition: form-data; name=\"file\"; filename=\"clip.wav\"\r\nContent-Type: audio/wav\r\n\r\n"
	body := make([]byte, 0, len(header)+len(clip)+32)
	body = append(body, header...)
	body = append(body, clip...)
	body = append(body, "\r\n"+split+"--\r\n"...)
	defer clear(body)
	reply := make([]byte, 65536)
	n := int(C.lookup(unsafe.Pointer(&body[0]), C.DWORD(len(body)), (*C.char)(unsafe.Pointer(&reply[0])), C.DWORD(len(reply))))
	if n == -429 {
		return quotaMessage
	}
	if n == -401 || n == -403 {
		return "AudD 拒绝访问，请检查账号或令牌"
	}
	if n <= -500 {
		return "AudD 服务暂时不可用，请稍后重试"
	}
	if n <= 0 {
		return "连接 AudD 失败，请检查网络后重试"
	}
	return recognitionResult(reply[:n])
}
func recognitionResult(data []byte) string {
	var r struct {
		Status string
		Result *struct{ Artist, Title string }
		Error  struct {
			Code int `json:"error_code"`
		}
	}
	if json.Unmarshal(data, &r) != nil {
		return "识曲服务返回异常"
	}
	if r.Status != "success" {
		switch r.Error.Code {
		case 900:
			return "请检查 AUDD_API_TOKEN"
		case 901:
			return quotaMessage
		case 300, 500:
			return "片段太短或无法解析，请换一段"
		}
		return "识曲服务暂时不可用"
	}
	if r.Result == nil || cleaned(r.Result.Title) == "" {
		return noMatch
	}
	name := cleaned(r.Result.Title)
	if artist := cleaned(r.Result.Artist); artist != "" {
		name += "  ·  " + artist
	} else {
		name += "  ·  未知艺人"
	}
	return name
}

func (d *display) recognitionPanel(a *player, i *input) {
	q := a.identify
	k := d.k
	x, y := d.w/2, d.h/2
	box(0, 0, d.w, d.h, 0, alpha(rl.Black, .52))
	box(x-246*k, y-104*k, 492*k, 208*k, 21*k, dark)
	rim(x-246*k, y-104*k, 492*k, 208*k, 21*k, alpha(accent, .33))
	heading := "识别本曲片段"
	if q.system {
		heading = "识别电脑声音"
	}
	d.text(heading, x-213*k, y-68*k, 20*k, 0, 0, 600, 0, white)
	if !q.system {
		d.text(clock(q.start)+"   /   "+clock(q.end), x+144*k, y-68*k, 13*k, 1, 0, 400, 2, sub)
	}
	if i.button("close", "关闭  Esc", x+211*k, y-68*k, k, sub) || i.pressed && !i.over(x, y, 492*k, 208*k) {
		a.dismissRecognition()
		return
	}
	if q.done != nil {
		text := q.result
		if text == "" {
			text = "正在识别，关闭后仍会完成本次请求"
		}
		if len(q.clip) > 0 && q.stop == nil && retryable(q.result) {
			d.text(text, x, y-23*k, 18*k, .5, 436*k, 600, 0, accent)
			d.label("加强识别会向 AudD 再发最多 4 个变速片段", x, y+10*k, 14*k, sub)
			hot := i.hit(x+136*k, y+61*k, 152*k, 38*k)
			box(x+60*k, y+42*k, 152*k, 38*k, 19*k, alpha(accent, .84+.16*flag(hot)))
			d.label("加强识别", x+136*k, y+61*k, 15*k, dark)
			if hot && i.pressed {
				a.retryRecognition()
			}
			d.label("Esc  丢弃片段", x-158*k, y+61*k, 14*k, sub)
			return
		}
		if q.stop != nil && q.result == "" {
			text = "正在变速识别，关闭可停止后续请求"
		}
		d.text(text, x, y+7*k, 18*k, .5, 442*k, 600, 0, accent)
		d.label("AudD  ·  识别结果不会修改曲库", x, y+66*k, 13*k, sub)
		return
	}
	if q.system {
		label, detail, action := "请播放音乐，采集时 Prism 会暂停，发送前需确认", "采集 10 秒，可能包含通知和通话声", "开始采集"
		if l := a.listening; l != nil {
			elapsed := min(float32(listenSeconds), float32(time.Since(l.since).Seconds()))
			label = fmt.Sprintf("正在听电脑声音    %.1f / %d 秒", elapsed, listenSeconds)
			detail = "仅暂存在内存，关闭可取消采集"
			action = "取消采集"
			box(x-213*k, y+29*k, 426*k, 3*k, k, alpha(white, .15))
			box(x-213*k, y+29*k, 426*k*elapsed/listenSeconds, 3*k, k, accent)
		} else if q.clip != nil {
			label = fmt.Sprintf("已采集 %.1f 秒电脑声音", float64(len(q.clip)-44)/(2*listenRate))
			detail = "确认发送此片段给 AudD，关闭将丢弃片段"
			action = "发送并识别"
		} else if q.result != "" {
			label = q.result
			detail = "请检查其他应用的输出设备后重试"
			action = "重新采集"
		}
		d.text(label, x-213*k, y-24*k, 16*k, 0, 426*k, 500, 0, white)
		d.text(detail, x-213*k, y+7*k, 14*k, 0, 430*k, 400, 0, sub)
		hot := i.hit(x+138*k, y+60*k, 150*k, 40*k)
		box(x+63*k, y+40*k, 150*k, 40*k, 19*k, alpha(accent, .84+flag(hot)*.16))
		d.label(action, x+138*k, y+60*k, 15*k, dark)
		if a.listening == nil && q.clip == nil {
			change := i.hit(x-81*k, y+60*k, 264*k, 40*k)
			box(x-213*k, y+40*k, 264*k, 40*k, 18*k, alpha(white, .07+.06*flag(change)))
			d.text("切换输出   "+q.device.name, x-81*k, y+60*k, 14*k, .5, 244*k, 500, 0, accent)
			if change && i.pressed {
				q.device = nextOutput(q.device, outputs())
				q.result = ""
			}
		} else {
			d.text(q.device.name, x-213*k, y+60*k, 14*k, 0, 253*k, 400, 0, sub)
		}
		if hot && i.pressed {
			if a.listening != nil {
				a.dismissRecognition()
			} else if q.clip == nil {
				a.startListening()
			} else {
				a.confirmRecognition()
			}
		}
		return
	}
	d.text(q.track.title, x-213*k, y-24*k, 16*k, 0, 422*k, 500, 0, white)
	d.text("仅将选中位置附近最多 12 秒的音频发送给 AudD", x-213*k, y+7*k, 14*k, 0, 432*k, 400, 0, sub)
	hot := i.hit(x+138*k, y+60*k, 150*k, 40*k)
	box(x+63*k, y+40*k, 150*k, 40*k, 19*k, alpha(accent, .84+flag(hot)*.16))
	d.label("发送并识别", x+138*k, y+60*k, 15*k, dark)
	d.label("Esc  取消", x-177*k, y+60*k, 14*k, sub)
	if hot && i.pressed {
		a.confirmRecognition()
	}
}
