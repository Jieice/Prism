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
static Source *active,*queued;
static int advanced,levelFrames,panFrames,fadeIn,fadeOut;
static float targetLevel=.6f,levelStep,pan,panTarget,panStep,nextGain;
static HANDLE faded;
static LONG lost;
static void notifyDevice(const ma_device_notification *n){
    if(n->type==ma_device_notification_type_stopped || n->type==ma_device_notification_type_rerouted){
        InterlockedExchange(&lost,1);if(endEvent)SetEvent(endEvent);
    }
}
int outputLost(void){return InterlockedExchange(&lost,0);}

static int started, rate;
static float cue[CUE_SAMPLES];
static int cueFrame=-1, cueChannel=-1, reverseOutput;
void reverseStereo(int reverse){
    AcquireSRWLockExclusive(&guard);
    reverseOutput=reverse;
    ReleaseSRWLockExclusive(&guard);
}
static float level=0.6f, gain=1, goal=1, step, peaks[2];
static int remaining, metering;
void setMeter(int enabled){
    AcquireSRWLockExclusive(&guard);
    metering=enabled;peaks[0]=peaks[1]=0;
    ReleaseSRWLockExclusive(&guard);
}
void adjustGain(float value,int immediate){
    AcquireSRWLockExclusive(&guard);
    goal=value;
    remaining=immediate?0:rate/4;
    if(remaining)step=(goal-gain)/remaining;
    else gain=goal;
    ReleaseSRWLockExclusive(&guard);
}
void meterLevels(float *levels){
    AcquireSRWLockExclusive(&guard);
    for(int j=0;j<2;j++){levels[j]=peaks[j];peaks[j]=0;}
    ReleaseSRWLockExclusive(&guard);
}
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
void fadeSong(void){
    if(!started || !rate)return;
    if(!faded)faded=CreateEventW(NULL,FALSE,FALSE,NULL);
    if(!faded)return;
    AcquireSRWLockExclusive(&guard);
    ResetEvent(faded);fadeOut=rate/50;
    ReleaseSRWLockExclusive(&guard);
    WaitForSingleObject(faded,80);
}
void pauseSong(Source* s){
    if (s!=active || !started)return;
    ma_device_stop(&output);
    started=0;active=NULL;fadeOut=0;cueFrame=-1;InterlockedExchange(&lost,0);
    if(output.playback.shareMode==ma_share_mode_exclusive){ma_device_uninit(&output);rate=0;}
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
void setLevel(float v){
    AcquireSRWLockExclusive(&guard);
    if(v==0)cueFrame=-1;
    targetLevel=v;levelFrames=active?rate/50:0;
    if(levelFrames)levelStep=(v-level)/levelFrames;else level=v;
    ReleaseSRWLockExclusive(&guard);
}
void setBalance(float v){
    AcquireSRWLockExclusive(&guard);
    panTarget=v;panFrames=active?rate/50:0;
    if(panFrames)panStep=(v-pan)/panFrames;else pan=v;
    ReleaseSRWLockExclusive(&guard);
}
int enqueue(Source *s,Source *next,float g){
    AcquireSRWLockExclusive(&guard);
    int ok=s==active && !advanced && !queued && s->rate==next->rate && !s->eof;
    if(ok){queued=next;nextGain=g;}
    ReleaseSRWLockExclusive(&guard);return ok;
}
int dequeue(int cancel){
    AcquireSRWLockExclusive(&guard);
    int result=advanced;advanced=0;
    if(cancel)queued=NULL;
    ReleaseSRWLockExclusive(&guard);return result;
}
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
static float field[4]={1,0,0,1}, destination[4]={1,0,0,1};
static int smoothing;
void speakerMix(float ll,float lr,float rl,float rr){
    AcquireSRWLockExclusive(&guard);
    destination[0]=ll;destination[1]=lr;destination[2]=rl;destination[3]=rr;
    smoothing=active?rate/50:0;
    if(!smoothing)memcpy(field,destination,sizeof(field));
    ReleaseSRWLockExclusive(&guard);
}
static void stereo(float *out,int n){
    if(!smoothing && field[0]==1 && field[3]==1 && field[1]==0 && field[2]==0)return;
    for(int j=0;j<n;j++,out+=2){
        if(smoothing){
            for(int k=0;k<4;k++)field[k]+=(destination[k]-field[k])/smoothing;
            smoothing--;
        }
        float l=out[0],r=out[1];
        out[0]=l*field[0]+r*field[1];out[1]=l*field[2]+r*field[3];
    }
}
static void process(float *out,int n){
    applyEQ(out,n);
    stereo(out,n);
    if(!metering && !remaining && !levelFrames && !panFrames && !fadeIn && !fadeOut && pan==0){
        const float scale=gain*level;
        for(int i=0;i<n*2;++i)out[i]*=scale;
        return;
    }
    for(int i=0;i<n;i++){
        if(remaining>0){gain+=step;if(--remaining==0)gain=goal;}
        if(levelFrames>0){level+=levelStep;if(--levelFrames==0)level=targetLevel;}
        if(panFrames>0){pan+=panStep;if(--panFrames==0)pan=panTarget;}
        float env=level;
        if(fadeIn>0)env*=1.f-(float)(--fadeIn)/(rate/50);
        if(fadeOut>0){env*=(float)(--fadeOut)/(rate/50);if(!fadeOut){fadeOut=-1;SetEvent(faded);}}
        if(fadeOut<0)env=0;
        for(int ch=0;ch<2;ch++){
            float x=out[2*i+ch]*gain*(1.f-fmaxf(0,ch?-pan:pan));
            if(metering && fabsf(x)>peaks[ch])peaks[ch]=fabsf(x);
            out[2*i+ch]=x*env;
        }
    }
}
static void render(ma_device* d,void* dst,const void* in,ma_uint32 frames){
    float *out=dst;
    AcquireSRWLockExclusive(&guard);
    int n=0;
    while(n<frames && active && !active->eof){
        int count=sampleBlock(active,out+2*n,frames-n);
        process(out+2*n,count);n+=count;
        if(active->at>=active->frames)active->eof=1;
        if(active->eof){
            if(queued){
                // 回调中只换指针，旧解码器交给主线程释放。
                active=queued;
                advanced=1;queued=NULL;gain=goal=nextGain;remaining=0;
            }
            if(endEvent)SetEvent(endEvent);
        }
    }
    if(n<frames)memset(out+n*2,0,(frames-n)*2*sizeof(float));
    // 在最终输出端叠加，避免均衡器或曲目增益放大换片音。
    if(cueFrame>=0){
        for(ma_uint32 j=0;j<frames;j++,cueFrame++){
            double pos=cueFrame*(double)CUE_HZ/rate;
            int k=(int)pos;
            if(k>=CUE_SAMPLES-1){cueFrame=-1;break;}
            float tick=(cue[k]+(cue[k+1]-cue[k])*(pos-k))*targetLevel;
            for(int ch=0;ch<2;ch++){
                if(cueChannel>=0 && ch!=cueChannel)continue;
                float x=out[2*j+ch];
                out[2*j+ch]=x+tick*fmaxf(0,1-fabsf(x));
            }
        }
    }
    if(reverseOutput)for(ma_uint32 j=0;j<frames;j++){float l=out[2*j];out[2*j]=out[2*j+1];out[2*j+1]=l;}
    ReleaseSRWLockExclusive(&guard);
}
Endpoint *listOutputs(unsigned *count){
    ma_context ctx;
    ma_backend backend=ma_backend_wasapi;
    ma_device_info* info=NULL;
    ma_uint32 n=0;
    *count=0;
    if(ma_context_init(&backend,1,NULL,&ctx)!=MA_SUCCESS)return NULL;
    Endpoint *list=NULL;
    if(ma_context_get_devices(&ctx,&info,&n,NULL,NULL)==MA_SUCCESS){
        list=calloc(n,sizeof(*list));
        if(list){
            for(unsigned j=0;j<n;j++){
                memcpy(list[j].id,info[j].id.wasapi,sizeof(list[j].id)-2);
                memcpy(list[j].name,info[j].name,sizeof(list[j].name)-1);
            }
            *count=n;
        }
    }
    ma_context_uninit(&ctx);
    return list;
}
int streamRate(void){return rate ? output.playback.internalSampleRate : 0;}
static int prepareOutput(int hz,const uint16_t *id,int exclusive){
    if(rate!=hz || (output.playback.shareMode==ma_share_mode_exclusive)!=!!exclusive){
        audioExit();
        ma_device_config cfg=ma_device_config_init(ma_device_type_playback);
        cfg.playback.format=ma_format_f32;cfg.playback.channels=2;
        cfg.sampleRate=hz;cfg.dataCallback=render;cfg.notificationCallback=notifyDevice;
        cfg.wasapi.noAutoStreamRouting=MA_TRUE;
        ma_device_id device={0};
        if(id && *id){
            wcsncpy((wchar_t*)device.wasapi,(const wchar_t*)id,63);
            cfg.playback.pDeviceID=&device;
        }
        cfg.playback.shareMode=exclusive?ma_share_mode_exclusive:ma_share_mode_shared;
        ma_backend backend=ma_backend_wasapi;
        ma_result ok=ma_device_init_ex(&backend,1,NULL,&cfg,&output);
        if(ok!=MA_SUCCESS)return 0;
        rate=hz;
        if(exclusive && (output.playback.shareMode!=ma_share_mode_exclusive || output.playback.internalSampleRate!=hz)){
            audioExit();return 0;
        }
    }
    return 1;
}
void stopCue(void){
    AcquireSRWLockExclusive(&guard);
    cueFrame=-1;
    int alone=started && !active;
    ReleaseSRWLockExclusive(&guard);
    if(alone)pauseSong(NULL);
}
int playCue(const float *data,const uint16_t *id,int channel){
    if(!targetLevel)return 0;
    if(!started && !prepareOutput(rate?rate:48000,id,0))return 0;
    AcquireSRWLockExclusive(&guard);
    memcpy(cue,data,sizeof(cue));cueChannel=channel;cueFrame=0;
    ReleaseSRWLockExclusive(&guard);
    if(!started){
        started=ma_device_start(&output)==MA_SUCCESS;
        if(!started){cueFrame=-1;audioExit();return 0;}
    }
    return 1;
}
int startSong(Source* s,const uint16_t *id,int exclusive){
    stopCue();
    if(!prepareOutput(s->rate,id,exclusive))return 0;
    InterlockedExchange(&lost,0);
    active=s;fadeIn=rate/50;fadeOut=0;level=targetLevel;levelFrames=0;pan=panTarget;panFrames=0;
    started=ma_device_start(&output)==MA_SUCCESS;
    if(!started){active=NULL;audioExit();}
    return started;
}

// Keep the loopback buffer native until the device thread has joined.
typedef struct {
    ma_device device;
    LONG used;
    int capacity;
    int16_t pcm[];
} ListenBuffer;
static void collectPCM(ma_device *device, void *out, const void *input, ma_uint32 frames){
    ListenBuffer *b=device->pUserData;
    LONG offset=InterlockedCompareExchange(&b->used,0,0);
    int n=min((int)frames,b->capacity-offset);
    if(n<=0 || !input)return;
    memcpy(b->pcm+2*offset,input,2*n*sizeof(int16_t));
    InterlockedExchange(&b->used,offset+n);
}
void *beginListen(int hz,int capacity,const uint16_t *id){
    ListenBuffer *b=calloc(1,sizeof(*b)+2*capacity*sizeof(int16_t));
    if(!b)return NULL;
    b->capacity=capacity;
    ma_device_config cfg=ma_device_config_init(ma_device_type_loopback);
    cfg.capture.format=ma_format_s16;cfg.capture.channels=2;cfg.sampleRate=hz;
    ma_device_id device={0};
    if(id && *id){
        wcsncpy((wchar_t*)device.wasapi,(const wchar_t*)id,63);
        cfg.capture.pDeviceID=&device;
    }
    cfg.dataCallback=collectPCM;cfg.pUserData=b;cfg.wasapi.noAutoStreamRouting=MA_TRUE;
    ma_backend backend=ma_backend_wasapi;
    if(ma_device_init_ex(&backend,1,NULL,&cfg,&b->device)!=MA_SUCCESS){free(b);return NULL;}
    if(ma_device_start(&b->device)!=MA_SUCCESS){ma_device_uninit(&b->device);free(b);return NULL;}
    return b;
}
int listenFrames(void *ptr){return InterlockedCompareExchange(&((ListenBuffer*)ptr)->used,0,0);}
int endListen(void *ptr,void *dst){
    ListenBuffer *b=ptr;
    ma_device_uninit(&b->device);
    int n=b->used;
    if(dst)memcpy(dst,b->pcm,2*n*sizeof(int16_t));
    SecureZeroMemory(b->pcm,2*n*sizeof(int16_t));free(b);return n;
}
