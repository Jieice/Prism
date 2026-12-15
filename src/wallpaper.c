#define COBJMACROS
#define WIN32_LEAN_AND_MEAN
#include <windows.h>
#include <commdlg.h>
#include <mfapi.h>
#include <mfidl.h>
#include <mfreadwrite.h>
#include "native.h"

int pickWallpaper(void *window,uint16_t *path,int limit){
    OPENFILENAMEW o={0};
    o.lStructSize=sizeof(o);o.hwndOwner=window;o.lpstrFile=(wchar_t*)path;o.nMaxFile=limit;
    o.lpstrFilter=L"Wallpapers (JPG, PNG, MP4, MOV, M4V)\0*.jpg;*.jpeg;*.png;*.mp4;*.mov;*.m4v\0Pictures\0*.jpg;*.jpeg;*.png\0Videos\0*.mp4;*.mov;*.m4v\0\0";
    o.Flags=OFN_EXPLORER|OFN_FILEMUSTEXIST|OFN_NOCHANGEDIR|OFN_DONTADDTORECENT;
    return GetOpenFileNameW(&o);
}

typedef struct {
    HMODULE platform,reader;
    HRESULT (WINAPI *shutdown)(void);
    IMFSourceReader *source;
    int w,h,stride,rows,top,left;
} Movie;
void movieClose(void *handle){
    Movie *m=handle;
    if(m->source)IMFSourceReader_Release(m->source);
    if(m->shutdown)m->shutdown();
    if(m->reader)FreeLibrary(m->reader);
    if(m->platform)FreeLibrary(m->platform);
    free(m);CoUninitialize();
}
#define REQUIRE(call) if(FAILED(call))goto done
#define VIDEO MF_SOURCE_READER_FIRST_VIDEO_STREAM
// 解码首帧时系统可能重新协商步长，只有尺寸不变才能继续复用帧缓冲。
static int movieFormat(Movie *m){
    IMFMediaType *type=NULL;GUID format;UINT64 shape=0;UINT32 stride=0;int ok=0;
    REQUIRE(IMFSourceReader_GetCurrentMediaType(m->source,VIDEO,&type));
    REQUIRE(IMFMediaType_GetGUID(type,&MF_MT_SUBTYPE,&format));
    if(!IsEqualGUID(&format,&MFVideoFormat_RGB32))goto done;
    REQUIRE(IMFMediaType_GetUINT64(type,&MF_MT_FRAME_SIZE,&shape));
    int w=shape>>32,h=(UINT32)shape;
    if(w<1||h<1||w>4096||h>4096||(int64_t)w*h>4096*2160)goto done;
    m->rows=h;m->top=0;m->left=0;
    MFVideoArea area={0};UINT32 used=0;
    if(SUCCEEDED(IMFMediaType_GetBlob(type,&MF_MT_MINIMUM_DISPLAY_APERTURE,(BYTE*)&area,sizeof(area),&used)) && used==sizeof(area)){
        m->top=area.OffsetY.value;m->left=area.OffsetX.value;
        if(m->top<0 || m->left<0 || area.Area.cx<=0 || area.Area.cy<=0 || area.Area.cx>w-m->left || area.Area.cy>h-m->top)goto done;
        w=area.Area.cx;h=area.Area.cy;
    }
    // H.264 解码后的缓冲区可能按宏块补齐，保留源视频的可见区域。
    if(!m->w){m->w=w;m->h=h;}
    if(w<m->w || h<m->h || w-m->w>=16 || h-m->h>=16)goto done;
    m->stride=SUCCEEDED(IMFMediaType_GetUINT32(type,&MF_MT_DEFAULT_STRIDE,&stride))?(LONG)stride:-4*w;
    ok=1;
done:
    if(type)IMFMediaType_Release(type);
    return ok;
}
// 按需加载系统解码器，缺少媒体组件时仍可用图片和本地音乐。
void *movieOpen(const uint16_t *path,int *w,int *h){
    if(FAILED(CoInitializeEx(NULL,COINIT_MULTITHREADED)))return NULL;
    Movie *m=calloc(1,sizeof(*m));
    if(!m){CoUninitialize();return NULL;}
    IMFAttributes *opts=NULL;IMFMediaType *want=NULL;IMFByteStream *file=NULL;
    int ok=0;
    m->platform=LoadLibraryExW(L"mfplat.dll",NULL,LOAD_LIBRARY_SEARCH_SYSTEM32);
    m->reader=LoadLibraryExW(L"mfreadwrite.dll",NULL,LOAD_LIBRARY_SEARCH_SYSTEM32);
    if(!m->platform||!m->reader)goto done;
#define IMPORT(lib,name) __typeof__(&name) fn##name=(void*)GetProcAddress(m->lib,#name);if(!fn##name)goto done
    IMPORT(platform,MFStartup);IMPORT(platform,MFShutdown);IMPORT(platform,MFCreateFile);
    IMPORT(platform,MFCreateAttributes);IMPORT(platform,MFCreateMediaType);
    IMPORT(reader,MFCreateSourceReaderFromByteStream);
    REQUIRE(fnMFStartup(MF_VERSION,MFSTARTUP_NOSOCKET));m->shutdown=fnMFShutdown;
    REQUIRE(fnMFCreateFile(MF_ACCESSMODE_READ,MF_OPENMODE_FAIL_IF_NOT_EXIST,MF_FILEFLAGS_NONE,(LPCWSTR)path,&file));
    REQUIRE(fnMFCreateAttributes(&opts,1));
    REQUIRE(IMFAttributes_SetUINT32(opts,&MF_SOURCE_READER_ENABLE_ADVANCED_VIDEO_PROCESSING,TRUE));
    REQUIRE(fnMFCreateSourceReaderFromByteStream(file,opts,&m->source));
    // 不创建音频输出，也不请求音轨样本。
    REQUIRE(IMFSourceReader_SetStreamSelection(m->source,MF_SOURCE_READER_ALL_STREAMS,FALSE));
    REQUIRE(IMFSourceReader_SetStreamSelection(m->source,VIDEO,TRUE));
    REQUIRE(fnMFCreateMediaType(&want));
    REQUIRE(IMFMediaType_SetGUID(want,&MF_MT_MAJOR_TYPE,&MFMediaType_Video));
    REQUIRE(IMFMediaType_SetGUID(want,&MF_MT_SUBTYPE,&MFVideoFormat_RGB32));
    REQUIRE(IMFSourceReader_SetCurrentMediaType(m->source,VIDEO,NULL,want));
    if(!movieFormat(m))goto done;
    *w=m->w;*h=m->h;ok=1;
done:
    if(want)IMFMediaType_Release(want);
    if(opts)IMFAttributes_Release(opts);
    if(file)IMFByteStream_Release(file);
    if(!ok){movieClose(m);return NULL;}
    return m;
}
// 返回首行朝上的 BGRA，着色器直接转换通道顺序。
int movieRead(void *handle,void *dst,int64_t *time100ns){
    Movie *m=handle;IMFSample *sample=NULL;IMFMediaBuffer *buf=NULL;
    DWORD flags=0,size=0;BYTE *base=NULL;LONGLONG timestamp=0;int ok=-1;
    REQUIRE(IMFSourceReader_ReadSample(m->source,VIDEO,0,NULL,&flags,&timestamp,&sample));
    if(flags&MF_SOURCE_READERF_ERROR)goto done;
    if((flags&MF_SOURCE_READERF_CURRENTMEDIATYPECHANGED) && !movieFormat(m))goto done;
    if(!sample){ok=(flags&MF_SOURCE_READERF_ENDOFSTREAM)?0:2;goto done;}
    REQUIRE(IMFSample_ConvertToContiguousBuffer(sample,&buf));
    // 系统转换器的实际行方向可能与媒体类型的默认步长不同。
    IMF2DBuffer *surface=NULL;
    if(SUCCEEDED(IMFMediaBuffer_QueryInterface(buf,&IID_IMF2DBuffer,(void**)&surface))){
        LONG pitch=0;
        if(SUCCEEDED(IMF2DBuffer_Lock2D(surface,&base,&pitch))){
            if(llabs((int64_t)pitch)>=4*(m->left+m->w)){
                base+=(int64_t)m->top*pitch+4*m->left;
                for(int y=0;y<m->h;y++)memcpy((BYTE*)dst+y*m->w*4,base+(int64_t)y*pitch,m->w*4);
                *time100ns=timestamp;ok=1;
            }
            IMF2DBuffer_Unlock2D(surface);
        }
        IMF2DBuffer_Release(surface);
        if(ok==1)goto done;
    }
    REQUIRE(IMFMediaBuffer_Lock(buf,&base,NULL,&size));
    int64_t step=m->stride, span=llabs(step);
    if(span>=4*(m->left+m->w) && span*(m->rows-1)+4*(m->left+m->w)<=size){
        if(step<0)base+=span*(m->rows-1);
        base+=m->top*step+4*m->left;
        for(int y=0;y<m->h;y++)memcpy((BYTE*)dst+y*m->w*4,base+y*step,m->w*4);
        *time100ns=timestamp;ok=1;
    }
    IMFMediaBuffer_Unlock(buf);
done:
    if(buf)IMFMediaBuffer_Release(buf);
    if(sample)IMFSample_Release(sample);
    return ok;
}
int movieRestart(void *handle){
    Movie *m=handle;PROPVARIANT zero={0};zero.vt=VT_I8;
    return SUCCEEDED(IMFSourceReader_SetCurrentPosition(m->source,&GUID_NULL,&zero));
}
