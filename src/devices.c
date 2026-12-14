#define WIN32_LEAN_AND_MEAN
#define COBJMACROS
#include <windows.h>
#include <initguid.h>
#include <mmdeviceapi.h>
#include <audioclient.h>
#include "native.h"
static IMMDeviceEnumerator *monitor;
static LONG changes;
static HRESULT WINAPI query(IMMNotificationClient *self,REFIID id,void **out){
    *out=NULL;
    if(IsEqualIID(id,&IID_IUnknown)||IsEqualIID(id,&IID_IMMNotificationClient)){*out=self;return S_OK;}
    return E_NOINTERFACE;
}
static ULONG WINAPI retain(IMMNotificationClient *self){return 2;}
static ULONG WINAPI release(IMMNotificationClient *self){return 1;}
static HRESULT WINAPI changed(IMMNotificationClient *self,LPCWSTR id,DWORD state){
    InterlockedOr(&changes,2);if(endEvent)SetEvent(endEvent);return S_OK;
}
static HRESULT WINAPI added(IMMNotificationClient *self,LPCWSTR id){return changed(self,id,0);}
static HRESULT WINAPI route(IMMNotificationClient *self,EDataFlow flow,ERole role,LPCWSTR id){
    if(flow==eRender && role==eConsole){InterlockedOr(&changes,1);if(endEvent)SetEvent(endEvent);}return S_OK;
}
static HRESULT WINAPI property(IMMNotificationClient *self,LPCWSTR id,const PROPERTYKEY key){return S_OK;}
static IMMNotificationClientVtbl ops={query,retain,release,changed,added,added,route,property};
static IMMNotificationClient listener={&ops};
int deviceChanged(void){return InterlockedExchange(&changes,0);}
void watchOutputs(int start){
    if(start){
        if(SUCCEEDED(CoCreateInstance(&CLSID_MMDeviceEnumerator,NULL,CLSCTX_ALL,&IID_IMMDeviceEnumerator,(void**)&monitor)))
            IMMDeviceEnumerator_RegisterEndpointNotificationCallback(monitor,&listener);
    }else if(monitor){
        IMMDeviceEnumerator_UnregisterEndpointNotificationCallback(monitor,&listener);
        IMMDeviceEnumerator_Release(monitor);monitor=NULL;
    }
}
int getMixRate(const uint16_t *id){
    IMMDevice *device=NULL;IAudioClient *client=NULL;WAVEFORMATEX *fmt=NULL;int hz=0;
    if(!monitor)return 0;
    HRESULT hr=*id?IMMDeviceEnumerator_GetDevice(monitor,(LPCWSTR)id,&device):IMMDeviceEnumerator_GetDefaultAudioEndpoint(monitor,eRender,eConsole,&device);
    if(FAILED(hr))return 0;
    if(SUCCEEDED(IMMDevice_Activate(device,&IID_IAudioClient,CLSCTX_ALL,NULL,(void**)&client))){
        if(SUCCEEDED(IAudioClient_GetMixFormat(client,&fmt))){hz=fmt->nSamplesPerSec;CoTaskMemFree(fmt);}
        IAudioClient_Release(client);
    }
    IMMDevice_Release(device);return hz;
}
