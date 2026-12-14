#define WIN32_LEAN_AND_MEAN
#include <windows.h>
#include <math.h>
#include <stdio.h>
#include "native.h"
// 设备和 MP3、WAV、Vorbis 解码器与 raylib 共享一份实现。
#define MA_NO_JACK
#define MA_NO_WAV
#define MA_NO_FLAC
#define MA_NO_MP3
#define MA_NO_RESOURCE_MANAGER
#define MA_NO_NODE_GRAPH
#define MA_NO_ENGINE
#define MA_NO_GENERATION
#include "miniaudio.h"
#define DR_FLAC_IMPLEMENTATION
#define DR_FLAC_NO_WIN32_IO
#include "dr_flac.h"
#include "dr_mp3.h"
#include "dr_wav.h"
#define STB_VORBIS_HEADER_ONLY
#include "stb_vorbis.c"

struct Source {
    int type,channels,rate,depth;
    uint64_t frames,at;
    int eof;
    union { drflac *fl; drmp3 mp; drwav wav; stb_vorbis *ogg; } d;
};
static SRWLOCK guard=SRWLOCK_INIT;
static ma_device output;
static Source* active;
static int started, rate;
static float level=0.6f;
typedef struct {
    int count;
    double trim;
    double coef[6][5], z[6][2][2];
} FilterBank;
static FilterBank now, incoming, pending;
static int waiting, ramp, elapsed;
void tune(const double* coeff,int count,double gain,int sampleRate,int immediate){
    FilterBank b={.count=count,.trim=gain};
    memcpy(b.coef,coeff,sizeof(b.coef));
    AcquireSRWLockExclusive(&guard);
    if(immediate){
        now=b; waiting=0; elapsed=0;
    }else{
        // 拖动时合并待处理的调节，避免中断正在进行的交叉淡化。
        pending=b;
        waiting=1;
    }
    ramp=sampleRate/50;
    ReleaseSRWLockExclusive(&guard);
}
static inline double filtered(FilterBank *b,int ch,double x){
    if(!b->count)return x;
    for(int j=0;j<b->count;j++){
        const double *c=b->coef[j];
        double *z=b->z[j][ch];
        double y=c[0]*x+z[0];
        z[0]=c[1]*x-c[3]*y+z[1];
        z[1]=c[2]*x-c[4]*y;
        x=y;
    }
    x*=b->trim;
    // 仅在滤波瞬态接近满幅时平滑限制峰值。
    double excess=fabs(x)-.97;
    if(excess>0)x=copysign(.97+.03*excess/(.03+excess),x);
    return x;
}
void applyEQ(float* data,int frames){
    if(!waiting && !elapsed && !now.count)return;
    for(int i=0;i<frames;++i){
        if(!elapsed && waiting){incoming=pending;waiting=0;elapsed=1;}
        double f=elapsed?(double)elapsed/ramp:0;
        for(int ch=0;ch<2;ch++){
            double x=data[2*i+ch],y=filtered(&now,ch,x);
            if(elapsed)y+=f*(filtered(&incoming,ch,x)-y);
            data[2*i+ch]=(float)y;
        }
        if(elapsed && ++elapsed>ramp){now=incoming;elapsed=0;}
    }
}
void pauseSong(Source* s){
    if (s==active && started) { ma_device_stop(&output); started=0; active=NULL; }
}
void audioExit(void){
    pauseSong(active);
    if(rate){ma_device_uninit(&output);rate=0;}
    active=NULL;
}
void closeSong(Source* s){
    if (!s) return;

    switch(s->type){
        case 1:drflac_close(s->d.fl);break;
        case 2:drmp3_uninit(&s->d.mp);break;
        case 3:drwav_uninit(&s->d.wav);break;
        case 4:stb_vorbis_close(s->d.ogg);break;
    }
    free(s);
}
Source* openSong(const uint16_t* path,int type){
    Source* s=calloc(1,sizeof(*s));
    if(!s)return NULL;
    s->type=type;
    switch(type){
        case 1:{
            drflac* f=drflac_open_file_w((const wchar_t*)path,NULL);
            if(!f)goto fail;
            s->d.fl=f; s->channels=f->channels; s->rate=f->sampleRate;
            s->depth=f->bitsPerSample; s->frames=f->totalPCMFrameCount;break;
        }
        case 2:{
            drmp3 *m=&s->d.mp;
            if(!drmp3_init_file_w(m,(const wchar_t*)path,NULL))goto fail;
            s->channels=m->channels;s->rate=m->sampleRate;
            s->frames=drmp3_get_pcm_frame_count(m);break;
        }
        case 3:{
            drwav *w=&s->d.wav;
            if(!drwav_init_file_w(w,(const wchar_t*)path,NULL))goto fail;
            s->channels=w->channels;s->rate=w->sampleRate;
            s->depth=w->bitsPerSample; s->frames=w->totalPCMFrameCount;break;
        }
        case 4:{
            FILE* fp=_wfopen((const wchar_t*)path,L"rb");
            if(!fp)goto fail;
            stb_vorbis* o=stb_vorbis_open_file(fp,1,NULL,NULL);
            if(!o)goto fail;
            s->d.ogg=o;stb_vorbis_info i=stb_vorbis_get_info(o);
            s->channels=i.channels;s->rate=i.sample_rate;s->frames=stb_vorbis_stream_length_in_samples(o);break;
        }
        default:goto fail;
    }
    if(s->rate<1000 || s->rate>768000 || s->channels<1 || s->channels>2 || !s->frames){closeSong(s);return NULL;}
    return s;
fail:free(s);return NULL;
}
unsigned hz(Source* s){return s->rate;}
unsigned bits(Source* s){return s->depth;}
double duration(Source* s){return (double)s->frames/s->rate;}
void setLevel(float v){AcquireSRWLockExclusive(&guard);level=v;ReleaseSRWLockExclusive(&guard);}
double position(Source* s){
    AcquireSRWLockShared(&guard);
    double r=s->eof ? duration(s) : (double)s->at/s->rate;
    ReleaseSRWLockShared(&guard);return r;
}
int seekSong(Source* s,double seconds){
    AcquireSRWLockExclusive(&guard);
    uint64_t f=(uint64_t)(seconds*s->rate);
    if(f>=s->frames) f=s->frames-1;
    int ok=0;
    switch(s->type){
        case 1:ok=drflac_seek_to_pcm_frame(s->d.fl,f);break;
        case 2:ok=drmp3_seek_to_pcm_frame(&s->d.mp,f);break;
        case 3:ok=drwav_seek_to_pcm_frame(&s->d.wav,f);break;
        case 4:ok=stb_vorbis_seek(s->d.ogg,(unsigned)f);break;
    }
    if(ok){
        s->at=f;s->eof=0;
        if(s==active){
            memset(now.z,0,sizeof(now.z));
            memset(incoming.z,0,sizeof(incoming.z));
        }
    }
    ReleaseSRWLockExclusive(&guard);
    return ok;
}
int sampleBlock(Source* s,float* out,int frames){
    int n=0;
    switch(s->type){
        case 1:n=drflac_read_pcm_frames_f32(s->d.fl,frames,out);break;
        case 2:n=drmp3_read_pcm_frames_f32(&s->d.mp,frames,out);break;
        case 3:n=drwav_read_pcm_frames_f32(&s->d.wav,frames,out);break;
        case 4:n=stb_vorbis_get_samples_float_interleaved(s->d.ogg,s->channels,out,frames*s->channels);break;
    }
    if(s->channels==1)for(int i=n-1;i>=0;--i)out[2*i]=out[2*i+1]=out[i];
    s->at+=n;
    if(n<frames)s->eof=1;
    return n;
}
static void render(ma_device* d,void* dst,const void* in,ma_uint32 frames){
    float *out=dst;
    AcquireSRWLockExclusive(&guard);
    int n=active && !active->eof ? sampleBlock(active,out,frames) : 0;
    applyEQ(out,n);
    for(int i=0;i<n*2;++i)out[i]*=level;
    if(n<frames)memset(out+n*2,0,(frames-n)*2*sizeof(float));
    ReleaseSRWLockExclusive(&guard);
}
int startSong(Source* s){
    if(rate!=s->rate){
        audioExit();
        ma_device_config cfg=ma_device_config_init(ma_device_type_playback);
        cfg.playback.format=ma_format_f32;cfg.playback.channels=2;
        cfg.sampleRate=s->rate;cfg.dataCallback=render;
        if(ma_device_init(NULL,&cfg,&output)!=MA_SUCCESS)return 0;
        rate=s->rate;
    }
    active=s;
    started=ma_device_start(&output)==MA_SUCCESS;
    if(!started)active=NULL;
    return started;
}
