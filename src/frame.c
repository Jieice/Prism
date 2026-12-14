#define WIN32_LEAN_AND_MEAN
#include <windows.h>
#include <windowsx.h>
#include <commdlg.h>
#include <shellapi.h>
#include <shlobj.h>
#include <dwmapi.h>
#include "native.h"
int musicPath(uint16_t *buf){return SUCCEEDED(SHGetFolderPathW(NULL,CSIDL_MYMUSIC,NULL,SHGFP_TYPE_CURRENT,(wchar_t*)buf));}
int pickSongs(void *win,uint16_t *files,int limit){
    OPENFILENAMEW of={0};
    of.lStructSize=sizeof(of);of.hwndOwner=win;of.lpstrFile=(wchar_t*)files;of.nMaxFile=limit;
    of.lpstrFilter=L"Music  (FLAC, MP3, WAV, OGG)\0*.flac;*.mp3;*.wav;*.ogg\0\0";
    of.Flags=OFN_ALLOWMULTISELECT|OFN_EXPLORER|OFN_FILEMUSTEXIST|OFN_NOCHANGEDIR|OFN_DONTADDTORECENT;
    return GetOpenFileNameW(&of);
}
static WNDPROC prev;
static int cinema;
static RECT windowed;
void setCinema(void* win,int on){
    HWND h=win;
    if(on==cinema)return;
    RECT r;
    if(on){
        MONITORINFO m={sizeof(m)};
        if(!GetMonitorInfoW(MonitorFromWindow(h,MONITOR_DEFAULTTONEAREST),&m))return;
        GetWindowRect(h,&windowed);
        r=m.rcMonitor;
    }else r=windowed;
    cinema=on;
    int corners=on?1:2;
    DwmSetWindowAttribute(h,33,&corners,sizeof(corners));
    SetWindowPos(h,NULL,r.left,r.top,r.right-r.left,r.bottom-r.top,SWP_NOACTIVATE|SWP_NOZORDER|SWP_FRAMECHANGED);
}
HANDLE endEvent;
void idleWait(int ms){
    MsgWaitForMultipleObjectsEx(endEvent ? 1 : 0,&endEvent,ms,QS_ALLINPUT,MWMO_INPUTAVAILABLE);
}
// 只在不透明前台窗口完整覆盖客户区时停画，部分可见时继续显示。
int covered(void *win){
    HWND h=win, top=GetForegroundWindow();
    if(!top || h==top || !IsWindowVisible(top) || IsIconic(top))return 0;
    if(GetWindowLongPtrW(top,GWL_EXSTYLE)&(WS_EX_LAYERED|WS_EX_TRANSPARENT))return 0;
    RECT target,bounds;
    if(!GetClientRect(h,&target))return 0;
    MapWindowPoints(h,NULL,(POINT*)&target,2);
    if(FAILED(DwmGetWindowAttribute(top,DWMWA_EXTENDED_FRAME_BOUNDS,&bounds,sizeof(bounds))))return 0;
    if(!IsZoomed(top))InflateRect(&bounds,-8,-8);
    if(bounds.left>target.left || bounds.top>target.top || bounds.right<target.right || bounds.bottom<target.bottom)return 0;
    HRGN area=CreateRectRgn(0,0,0,0);
    if(!area)return 0;
    int shape=GetWindowRgn(top,area);
    DeleteObject(area);
    return shape==ERROR;
}
static uint16_t *dropped;
uint16_t* takeDrop(void){uint16_t *ret=dropped;dropped=NULL;return ret;}
static LRESULT CALLBACK handle(HWND h,UINT m,WPARAM w,LPARAM l){
    if(m==WM_DROPFILES){
        HDROP drop=(HDROP)w;
        const UINT count=DragQueryFileW(drop,0xffffffff,NULL,0);
        size_t need=1;
        for(UINT i=0;i<count;i++)need+=1+DragQueryFileW(drop,i,NULL,0);
        free(dropped);dropped=calloc(need,sizeof(uint16_t));
        if(dropped){
            size_t off=0;
            for(UINT i=0;i<count;++i){
                UINT n=DragQueryFileW(drop,i,NULL,0);
                off+=1+DragQueryFileW(drop,i,(wchar_t*)dropped+off,n+1);
            }
        }
        DragFinish(drop);return 0;
    }
    if(m==WM_NCHITTEST){
        if(cinema)return HTCLIENT;
        RECT r;GetClientRect(h,&r);POINT p={GET_X_LPARAM(l),GET_Y_LPARAM(l)};ScreenToClient(h,&p);
        if(!IsZoomed(h)){
            int a=p.x<6,b=p.x>r.right-6,c=p.y<6,d=p.y>r.bottom-6;
            if(c)return a?HTTOPLEFT:b?HTTOPRIGHT:HTTOP;
            if(d)return a?HTBOTTOMLEFT:b?HTBOTTOMRIGHT:HTBOTTOM;
            if(a||b)return a?HTLEFT:HTRIGHT;
        }

        float scale=min(1.38f,max(.83f,min(r.right/1220.f,r.bottom/795.f)));
        int pad=(int)(166*scale);
        if(p.y<62*scale && p.x<r.right-282*scale && (p.x<r.right/2-pad || p.x>r.right/2+pad))return HTCAPTION;
        return HTCLIENT;
    }
    if(m==WM_GETMINMAXINFO){
        MINMAXINFO *i=(MINMAXINFO*)l;
        MONITORINFO mon={sizeof(mon)};
        if(GetMonitorInfoW(MonitorFromWindow(h,MONITOR_DEFAULTTONEAREST),&mon)){
            RECT r=cinema?mon.rcMonitor:mon.rcWork;
            i->ptMaxPosition=(POINT){r.left-mon.rcMonitor.left,r.top-mon.rcMonitor.top};
            i->ptMaxSize=(POINT){r.right-r.left,r.bottom-r.top};
        }
        i->ptMinTrackSize=(POINT){840,570};return 0;
    }
    if(m==WM_NCCALCSIZE)return 0;
    if(m==WM_KEYDOWN && w==VK_F12)return 0;
    return CallWindowProcW(prev,h,m,w,l);
}
void setupFrame(void *win){
    HWND h=win;
    cinema=0;
    if(!endEvent)endEvent=CreateEventW(NULL,FALSE,FALSE,NULL);
    DragAcceptFiles(h,TRUE);
    prev=(WNDPROC)SetWindowLongPtrW(h,GWLP_WNDPROC,(LONG_PTR)handle);
    SetWindowLongPtrW(h,GWL_STYLE,GetWindowLongPtrW(h,GWL_STYLE)|WS_THICKFRAME|WS_MAXIMIZEBOX|WS_MINIMIZEBOX|WS_SYSMENU);
    SetWindowPos(h,NULL,0,0,0,0,SWP_NOSIZE|SWP_NOMOVE|SWP_NOZORDER|SWP_NOACTIVATE|SWP_FRAMECHANGED);
    int round=2; DwmSetWindowAttribute(h,33,&round,sizeof(round));
    HICON icon=LoadIconW(GetModuleHandleW(NULL),MAKEINTRESOURCEW(1));
    if(icon){SendMessageW(h,WM_SETICON,ICON_BIG,(LPARAM)icon);SendMessageW(h,WM_SETICON,ICON_SMALL,(LPARAM)icon);}
}
void windowCmd(void *win,int cmd){ShowWindow(win,cmd==1?SW_MINIMIZE:(IsZoomed(win)?SW_RESTORE:SW_MAXIMIZE));}
unsigned char *raster(const uint16_t* text,int size,int weight,int family,int* width,int* height){
    HDC dc=CreateCompatibleDC(NULL);
    const wchar_t *name=family==1?L"Segoe UI":family==2?L"Bahnschrift":L"Microsoft YaHei UI";
    HFONT font=CreateFontW(-size,0,0,0,weight,0,0,0,DEFAULT_CHARSET,OUT_DEFAULT_PRECIS,CLIP_DEFAULT_PRECIS,ANTIALIASED_QUALITY,DEFAULT_PITCH,name);
    HGDIOBJ old=SelectObject(dc,font);SIZE sz={0};int n=lstrlenW((LPCWSTR)text);
    GetTextExtentPoint32W(dc,(LPCWSTR)text,n,&sz);
    int w=*width=min(sz.cx+6,8192),h=*height=sz.cy+4;
    BITMAPINFO inf={0};inf.bmiHeader.biSize=sizeof(BITMAPINFOHEADER);inf.bmiHeader.biWidth=w;inf.bmiHeader.biHeight=-h;inf.bmiHeader.biPlanes=1;inf.bmiHeader.biBitCount=32;
    unsigned char *data=NULL,*out=NULL;HBITMAP b=CreateDIBSection(dc,&inf,DIB_RGB_COLORS,(void**)&data,NULL,0);
    if(b){
        HGDIOBJ before=SelectObject(dc,b); SetBkColor(dc,RGB(0,0,0));SetTextColor(dc,RGB(255,255,255));
        TextOutW(dc,3,2,(LPCWSTR)text,n);GdiFlush();out=malloc(w*h*4);
        if(out)for(int i=0;i<w*h;i++){
            out[4*i]=out[4*i+1]=out[4*i+2]=255;out[4*i+3]=data[4*i+1];
        }
        SelectObject(dc,before);DeleteObject(b);
    }
    SelectObject(dc,old);DeleteObject(font);DeleteDC(dc);return out;
}
