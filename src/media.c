#define COBJMACROS
#define WIN32_LEAN_AND_MEAN
#define WIDL_using_Windows_Media
#define WIDL_using_Windows_Foundation
#include <windows.h>
#include <initguid.h>
#include <roapi.h>
#include <winstring.h>
#include <windows.media.h>
#include <systemmediatransportcontrolsinterop.h>
#include "native.h"

typedef ITypedEventHandler_SystemMediaTransportControls_SystemMediaTransportControlsButtonPressedEventArgs Handler;
typedef ITypedEventHandler_SystemMediaTransportControls_SystemMediaTransportControlsButtonPressedEventArgsVtbl HandlerVtbl;
static ISystemMediaTransportControls *controls;
static EventRegistrationToken token;
static HWND volatile target;
static int initialized;
static HRESULT WINAPI query(Handler *self, REFIID id,void **out){
    *out=NULL;
    if(IsEqualIID(id,&IID_IUnknown)||IsEqualIID(id,&IID_IAgileObject)||
       IsEqualIID(id,&IID_ITypedEventHandler_SystemMediaTransportControls_SystemMediaTransportControlsButtonPressedEventArgs)){
        *out=self;return S_OK;
    }
    return E_NOINTERFACE;
}
// 处理器与进程同寿命。系统线程只投递消息，由主线程修改播放状态。
static ULONG WINAPI retain(Handler *self){return 2;}
static ULONG WINAPI release(Handler *self){return 1;}
static HRESULT WINAPI press(Handler *self,ISystemMediaTransportControls *sender,ISystemMediaTransportControlsButtonPressedEventArgs *args){
    SystemMediaTransportControlsButton key;
    HWND h=InterlockedCompareExchangePointer((void *volatile*)&target,NULL,NULL);
    if(!h || FAILED(args->lpVtbl->get_Button(args,&key)))return S_OK;
    int cmd=0;
    switch(key){
    case SystemMediaTransportControlsButton_Play:cmd=PR_PLAY;break;
    case SystemMediaTransportControlsButton_Stop:
    case SystemMediaTransportControlsButton_Pause:cmd=PR_PAUSE;break;
    case SystemMediaTransportControlsButton_Next:cmd=PR_NEXT;break;
    case SystemMediaTransportControlsButton_Previous:cmd=PR_PREV;break;
    default:return S_OK;
    }
    PostMessageW(h,PR_MESSAGE,cmd,0);return S_OK;
}
static HandlerVtbl ops={query,retain,release,press};
static Handler handler={&ops};
static HSTRING hs(const wchar_t *value){HSTRING s=NULL;WindowsCreateString(value,lstrlenW(value),&s);return s;}
int connectMedia(void *win){
    HRESULT hr=RoInitialize(RO_INIT_SINGLETHREADED);
    initialized=SUCCEEDED(hr);
    if(!initialized && hr!=RPC_E_CHANGED_MODE)return 0;
    HSTRING name=hs(L"Windows.Media.SystemMediaTransportControls");
    ISystemMediaTransportControlsInterop *factory=NULL;
    hr=RoGetActivationFactory(name,&IID_ISystemMediaTransportControlsInterop,(void**)&factory);
    WindowsDeleteString(name);
    if(FAILED(hr))return 0;
    hr=factory->lpVtbl->GetForWindow(factory,win,&IID_ISystemMediaTransportControls,(void**)&controls);
    factory->lpVtbl->Release(factory);
    if(FAILED(hr))return 0;
    ISystemMediaTransportControls *c=controls;
    if(FAILED(c->lpVtbl->add_ButtonPressed(c,&handler,&token))){c->lpVtbl->Release(c);controls=NULL;return 0;}
    InterlockedExchangePointer((void *volatile*)&target,win);
    c->lpVtbl->put_IsPlayEnabled(c,1);c->lpVtbl->put_IsPauseEnabled(c,1);
    c->lpVtbl->put_IsNextEnabled(c,1);c->lpVtbl->put_IsPreviousEnabled(c,1);
    return 1;
}
void updateMedia(const uint16_t *title,const uint16_t *artist,int playing){
    ISystemMediaTransportControls *c=controls;if(!c)return;
    c->lpVtbl->put_IsEnabled(c,1);
    c->lpVtbl->put_PlaybackStatus(c,playing?MediaPlaybackStatus_Playing:MediaPlaybackStatus_Paused);
    ISystemMediaTransportControlsDisplayUpdater *u=NULL;
    if(FAILED(c->lpVtbl->get_DisplayUpdater(c,&u)))return;
    u->lpVtbl->put_Type(u,MediaPlaybackType_Music);
    IMusicDisplayProperties *music=NULL;
    if(SUCCEEDED(u->lpVtbl->get_MusicProperties(u,&music))){
        HSTRING t=hs((wchar_t*)title),a=hs((wchar_t*)artist);
        music->lpVtbl->put_Title(music,t);music->lpVtbl->put_Artist(music,a);
        WindowsDeleteString(t);WindowsDeleteString(a);music->lpVtbl->Release(music);
        u->lpVtbl->Update(u);
    }
    u->lpVtbl->Release(u);
}
void disconnectMedia(void){
    InterlockedExchangePointer((void *volatile*)&target,NULL);
    if(controls){controls->lpVtbl->remove_ButtonPressed(controls,token);controls->lpVtbl->put_IsEnabled(controls,0);controls->lpVtbl->Release(controls);controls=NULL;}
    if(initialized){RoUninitialize();initialized=0;}
}
