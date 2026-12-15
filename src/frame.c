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
    of.lpstrFilter=L"Music  (FLAC, MP3, WAV, OGG, M3U8)\0*.flac;*.mp3;*.wav;*.ogg;*.m3u8;*.m3u\0\0";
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
static int tiny,dragMini;
static POINT clickPoint,grab;
static DWORD clickTime;
static RECT previousFrame;
static HWND lyricWindow;
static UINT taskbar;
static NOTIFYICONDATAW tray;
static int actions[32],head,tail;
static void action(int n){if((tail+1)%32!=head){actions[tail]=n;tail=(tail+1)%32;}}
int takeAction(void){if(head==tail)return 0;int n=actions[head];head=(head+1)%32;return n;}
int toTray(void *win,int hide){
    if(hide){
        tray.cbSize=sizeof(tray);tray.hWnd=win;tray.uID=1;tray.uFlags=NIF_ICON|NIF_MESSAGE|NIF_TIP;
        tray.uCallbackMessage=WM_APP+62;tray.hIcon=(HICON)SendMessageW(win,WM_GETICON,ICON_SMALL,0);
        lstrcpyW(tray.szTip,L"Prism");
        if(!Shell_NotifyIconW(NIM_ADD,&tray)){tray.hWnd=NULL;return 0;}
        ShowWindow(win,SW_HIDE);
    }else if(tray.hWnd){
        Shell_NotifyIconW(NIM_DELETE,&tray);tray.hWnd=NULL;
        if(win){ShowWindow(win,SW_SHOW);SetForegroundWindow(win);}
    }
    return 1;
}
static void trayMenu(HWND h){
    HMENU menu=CreatePopupMenu();POINT p;GetCursorPos(&p);
    AppendMenuW(menu,0,PR_RESTORE,L"打开 Prism");AppendMenuW(menu,MF_SEPARATOR,0,NULL);
    AppendMenuW(menu,0,PR_PREV,L"上一首");AppendMenuW(menu,0,PR_TOGGLE,L"播放 / 暂停");AppendMenuW(menu,0,PR_NEXT,L"下一首");
    AppendMenuW(menu,0,PR_DESKTOP,L"桌面歌词");AppendMenuW(menu,MF_SEPARATOR,0,NULL);AppendMenuW(menu,0,PR_EXIT,L"退出");
    SetForegroundWindow(h);int cmd=TrackPopupMenu(menu,TPM_RETURNCMD|TPM_RIGHTBUTTON,p.x,p.y,0,h,NULL);DestroyMenu(menu);
    if(cmd)action(cmd);PostMessageW(h,WM_NULL,0,0);
}
void miniFrame(void *win,int on){
    HWND h=win;if(tiny==on)return;
    RECT r=previousFrame;
    if(on){
        GetWindowRect(h,&previousFrame);MONITORINFO m={sizeof(m)};
        GetMonitorInfoW(MonitorFromWindow(h,MONITOR_DEFAULTTONEAREST),&m);
        int x=m.rcWork.right-412,y=m.rcWork.bottom-344;r=(RECT){x,y,x+392,y+320};
    }
    clickTime=0;if(dragMini){dragMini=0;ReleaseCapture();}tiny=on;
    // 与 GLFW 相同，只在迷你窗口启用桌面合成的透明区域。
    DWM_BLURBEHIND bb={0};bb.dwFlags=DWM_BB_ENABLE;bb.fEnable=on;
    if(on){bb.dwFlags|=DWM_BB_BLURREGION;bb.hRgnBlur=CreateRectRgn(0,0,-1,-1);}
    DwmEnableBlurBehindWindow(h,&bb);if(bb.hRgnBlur)DeleteObject(bb.hRgnBlur);
    SetWindowPos(h,on?HWND_TOPMOST:HWND_NOTOPMOST,r.left,r.top,r.right-r.left,r.bottom-r.top,SWP_NOACTIVATE|SWP_FRAMECHANGED);
}
static LRESULT CALLBACK caption(HWND h,UINT m,WPARAM w,LPARAM l){
    if(m==WM_NCHITTEST)return HTCAPTION;
    if(m==WM_NCRBUTTONUP||m==WM_CLOSE){action(PR_DESKTOP);return 0;}
    if(m==WM_MOUSEACTIVATE)return MA_NOACTIVATE;
    return DefWindowProcW(h,m,w,l);
}
int desktopText(const uint16_t *one,const uint16_t *two,int show){
    if(!one){if(lyricWindow)ShowWindow(lyricWindow,SW_HIDE);return 1;}
    RECT r;SystemParametersInfoW(SPI_GETWORKAREA,0,&r,0);
    int width=min(1100,r.right-r.left-20),height=104;
    if(!lyricWindow){
        WNDCLASSW cls={0};cls.lpfnWndProc=caption;cls.hInstance=GetModuleHandleW(NULL);cls.lpszClassName=L"PrismCaption";cls.hCursor=LoadCursor(NULL,IDC_SIZEALL);
        RegisterClassW(&cls);
        lyricWindow=CreateWindowExW(WS_EX_TOOLWINDOW|WS_EX_TOPMOST|WS_EX_NOACTIVATE|WS_EX_LAYERED,cls.lpszClassName,L"",WS_POPUP,(r.left+r.right-width)/2,r.bottom-152,width,height,NULL,NULL,cls.hInstance,NULL);
    }
    if(!lyricWindow)return 0;
    HDC dc=CreateCompatibleDC(NULL);BITMAPINFO info={0};info.bmiHeader.biSize=sizeof(BITMAPINFOHEADER);info.bmiHeader.biWidth=width;info.bmiHeader.biHeight=-height;info.bmiHeader.biPlanes=1;info.bmiHeader.biBitCount=32;
    DWORD *pixels=NULL;HBITMAP bmp=CreateDIBSection(dc,&info,DIB_RGB_COLORS,(void**)&pixels,NULL,0);
    if(!bmp){DeleteDC(dc);return 0;}
    HGDIOBJ old=SelectObject(dc,bmp);SetBkMode(dc,TRANSPARENT);SetTextColor(dc,RGB(255,255,255));
    for(int j=0;j<2;j++){
        if(j&&(!two||!*two))break;
        HFONT f=CreateFontW(j?-23:-35,0,0,0,j?500:700,0,0,0,DEFAULT_CHARSET,0,0,ANTIALIASED_QUALITY,0,L"Microsoft YaHei UI");
        HGDIOBJ saved=SelectObject(dc,f);RECT area={6,j?55:0,width-6,j||!two||!*two?height:57};
        DrawTextW(dc,(wchar_t*)(j?two:one),-1,&area,DT_CENTER|DT_VCENTER|DT_SINGLELINE|DT_END_ELLIPSIS|DT_NOPREFIX);
        SelectObject(dc,saved);DeleteObject(f);
    }
    GdiFlush();
    // 将字形覆盖率转换为预乘透明度，描边只落在文字周围。
    for(int y=height-1;y>=0;y--)for(int x=width-1;x>=0;x--){
        int n=y*width+x,a=pixels[n]&255,b=0;
        if(y>2&&x>1&&x<width-2){for(int k=-1;k<=1;k++)b=max(b,(int)(pixels[n-width*2+k]&255));}
        pixels[n]=((DWORD)(a+(255-a)*b/300)<<24)|(a<<16)|((a*(y<56?222:245)/255)<<8)|(a*(y<56?171:255)/255);
    }
    POINT zero={0};SIZE size={width,height};BLENDFUNCTION blend={AC_SRC_OVER,0,255,AC_SRC_ALPHA};
    BOOL ok=UpdateLayeredWindow(lyricWindow,NULL,NULL,&size,dc,&zero,0,&blend,ULW_ALPHA);if(show)ShowWindow(lyricWindow,SW_SHOWNOACTIVATE);
    SelectObject(dc,old);DeleteObject(bmp);DeleteDC(dc);return ok;
}
static LRESULT CALLBACK handle(HWND h,UINT m,WPARAM w,LPARAM l){
    if(m==PR_MESSAGE){action((int)w);return 0;}
    if(m==taskbar && tray.hWnd){if(!Shell_NotifyIconW(NIM_ADD,&tray))action(PR_RESTORE);return 0;}
    if(m==WM_APP+62){if(l==WM_LBUTTONUP)action(PR_RESTORE);if(l==WM_RBUTTONUP)trayMenu(h);return 0;}
    if(m==WM_APPCOMMAND){
        switch(GET_APPCOMMAND_LPARAM(l)){
        case APPCOMMAND_MEDIA_PLAY_PAUSE:action(PR_TOGGLE);return TRUE;
        case APPCOMMAND_MEDIA_NEXTTRACK:action(PR_NEXT);return TRUE;
        case APPCOMMAND_MEDIA_PREVIOUSTRACK:action(PR_PREV);return TRUE;
        case APPCOMMAND_MEDIA_PLAY:action(PR_PLAY);return TRUE;
        case APPCOMMAND_MEDIA_PAUSE:case APPCOMMAND_MEDIA_STOP:action(PR_PAUSE);return TRUE;
        }
    }
    // GLFW 的窗口类未注册 CS_DBLCLKS，按系统双击间隔和范围判断。
    if(tiny && m==WM_LBUTTONDOWN && GET_Y_LPARAM(l)<258){
        POINT p={GET_X_LPARAM(l),GET_Y_LPARAM(l)};grab=p;ClientToScreen(h,&p);
        DWORD now=GetMessageTime();
        if(clickTime && now-clickTime<=GetDoubleClickTime() && abs(p.x-clickPoint.x)<=GetSystemMetrics(SM_CXDOUBLECLK)/2 && abs(p.y-clickPoint.y)<=GetSystemMetrics(SM_CYDOUBLECLK)/2){clickTime=0;action(PR_MINI);return 0;}
        clickTime=now;clickPoint=p;dragMini=1;SetCapture(h);return 0;
    }
    if(tiny && dragMini && m==WM_MOUSEMOVE){
        POINT p;GetCursorPos(&p);SetWindowPos(h,NULL,p.x-grab.x,p.y-grab.y,0,0,SWP_NOSIZE|SWP_NOZORDER|SWP_NOACTIVATE);return 0;
    }
    if(m==WM_CAPTURECHANGED)dragMini=0;
    if(dragMini && m==WM_LBUTTONUP){dragMini=0;ReleaseCapture();return 0;}
    if(m==WM_NCLBUTTONDBLCLK && tiny){action(PR_MINI);return 0;}
    if(m==WM_DESTROY){toTray(NULL,0);if(lyricWindow){DestroyWindow(lyricWindow);lyricWindow=NULL;}}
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
        if(tiny)return HTCLIENT;
        if(!IsZoomed(h)){
            int a=p.x<6,b=p.x>r.right-6,c=p.y<6,d=p.y>r.bottom-6;
            if(c)return a?HTTOPLEFT:b?HTTOPRIGHT:HTTOP;
            if(d)return a?HTBOTTOMLEFT:b?HTBOTTOMRIGHT:HTBOTTOM;
            if(a||b)return a?HTLEFT:HTRIGHT;
        }

        float scale=min(1.38f,max(.83f,min(r.right/1220.f,r.bottom/795.f)));
        int pad=(int)(166*scale);
        if(p.x>294*scale && p.y<62*scale && p.x<r.right-351*scale && (p.x<r.right/2-pad || p.x>r.right/2+pad))return HTCAPTION;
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
        i->ptMinTrackSize=tiny?(POINT){392,320}:(POINT){840,570};return 0;
    }
    if(m==WM_NCCALCSIZE)return 0;
    if(m==WM_KEYDOWN && w==VK_F12)return 0;
    return CallWindowProcW(prev,h,m,w,l);
}
void setupFrame(void *win){
    HWND h=win;
    cinema=tiny=head=tail=0;taskbar=RegisterWindowMessageW(L"TaskbarCreated");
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

int saveList(void *win,uint16_t *file,int n){
 OPENFILENAMEW of={0}; of.lStructSize=sizeof(of);of.hwndOwner=win;of.lpstrFile=(wchar_t*)file;of.nMaxFile=n;
 of.lpstrFilter=L"M3U8\0*.m3u8\0\0";of.lpstrDefExt=L"m3u8";
 of.Flags=OFN_NOCHANGEDIR|OFN_DONTADDTORECENT|OFN_OVERWRITEPROMPT|OFN_PATHMUSTEXIST;
 return GetSaveFileNameW(&of);
}
