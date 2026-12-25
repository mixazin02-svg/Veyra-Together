// SPDX-License-Identifier: GPL-3.0-only
// Apply the UI preference before Veyra creates its Qt application.
#include <windows.h>
#include <string>
#include <iterator>
#include <fstream>
#include <filesystem>

// 17.1: something to see at once. Windows needs seconds to read Veyra's files the
// first time in a day, and until now nothing on the screen said that it had begun.
namespace splash {
constexpr int W=420, H=196;
constexpr UINT STEP=40;
struct Look { bool light=false, russian=true; COLORREF accent=RGB(0xff,0x7a,0x4f); };
Look look;
ULONGLONG begun=0;
double scale=1;
HWND found=nullptr;

// what the program was told to look like: view.json (assist.go)
Look read() {
    Look v;
    v.russian=PRIMARYLANGID(GetUserDefaultUILanguage())==LANG_RUSSIAN;
    wchar_t dir[32768]{};
    const DWORD n=GetEnvironmentVariableW(L"LOCALAPPDATA",dir,32768);
    if(!n || n>=32768) return v;
    std::ifstream in(std::filesystem::path(dir)/L"VeyraTogether"/L"view.json");
    std::string text((std::istreambuf_iterator<char>(in)),std::istreambuf_iterator<char>());
    if(text.size()>4096) return v;
    const auto has=[&](const char* s){return text.find(s)!=std::string::npos;};
    v.light=has("\"theme\":\"light\"");
    if(has("\"lang\":\"en\"")) v.russian=false; else if(has("\"lang\":\"ru\"")) v.russian=true;
    return v;
}
// Veyra's own window is up: it belongs to app/veyra_qml_ui.exe of this folder
BOOL CALLBACK window(HWND w,LPARAM dir) {
    if(!IsWindowVisible(w) || GetWindow(w,GW_OWNER)) return TRUE;
    RECT r{}; GetWindowRect(w,&r);
    if(r.right-r.left<300 || r.bottom-r.top<200) return TRUE;
    DWORD pid=0; GetWindowThreadProcessId(w,&pid);
    HANDLE p=pid?OpenProcess(PROCESS_QUERY_LIMITED_INFORMATION,FALSE,pid):nullptr;
    if(!p) return TRUE;
    wchar_t name[32768]{}; DWORD n=32768;
    const bool mine=QueryFullProcessImageNameW(p,0,name,&n) && !_wcsicmp(name,reinterpret_cast<const std::wstring*>(dir)->c_str());
    CloseHandle(p);
    if(mine) found=w;
    return !mine;
}
LRESULT CALLBACK proc(HWND w,UINT m,WPARAM a,LPARAM b) {
    if(m==WM_ERASEBKGND) return 1;
    if(m==WM_TIMER) { InvalidateRect(w,nullptr,FALSE); return 0; }
    if(m==WM_PAINT) {
        PAINTSTRUCT ps; HDC screen=BeginPaint(w,&ps);
        RECT r; GetClientRect(w,&r);
        HDC dc=CreateCompatibleDC(screen); HBITMAP bmp=CreateCompatibleBitmap(screen,r.right,r.bottom); auto old=SelectObject(dc,bmp);
        const auto fill=[&](int x,int y,int cx,int cy,COLORREF c){ RECT q{x,y,x+cx,y+cy}; SetDCBrushColor(dc,c); FillRect(dc,&q,static_cast<HBRUSH>(GetStockObject(DC_BRUSH))); };
        const auto px=[](double v){return int(v*scale+.5);};
        const COLORREF back=look.light?RGB(0xf2,0xf3,0xf6):RGB(0x0c,0x0e,0x20), ink=look.light?RGB(0x15,0x18,0x2c):RGB(255,255,255), dim=look.light?RGB(0x5a,0x60,0x78):RGB(0xb4,0xba,0xdc);
        fill(0,0,r.right,r.bottom,back);
        SetBkMode(dc,TRANSPARENT);
        const auto say=[&](const wchar_t* t,int y,int size,int weight,COLORREF c){
            HFONT f=CreateFontW(-px(size),0,0,0,weight,0,0,0,DEFAULT_CHARSET,0,0,CLEARTYPE_QUALITY,0,L"Segoe UI"); auto was=SelectObject(dc,f); SetTextColor(dc,c);
            RECT q{px(32),px(y),r.right-px(32),r.bottom}; DrawTextW(dc,t,-1,&q,DT_SINGLELINE|DT_NOPREFIX); SelectObject(dc,was); DeleteObject(f); };
        say(L"Veyra Together",44,30,FW_SEMIBOLD,ink);
        // after some seconds the reason: the wait is not the program hanging
        const int past=int(GetTickCount64()-begun);
        const bool slow=past>6000;
        say(look.russian?(slow?L"Windows читает файлы. Первый раз за день это дольше.":L"Открываю"):(slow?L"Windows is reading the files. The first time in a day takes longer.":L"Opening"),92,15,FW_NORMAL,dim);
        // a light that runs along the line
        const int x0=px(32), y=px(146), len=r.right-2*x0, part=len/4, h=px(4);
        fill(x0,y,len,h,look.light?RGB(0xd9,0xdd,0xe8):RGB(0x26,0x2a,0x4a));
        const int at=int(past*0.001*len/1.1)%(len+part)-part, from=at<0?0:at, to=at+part>len?len:at+part;
        if(to>from) fill(x0+from,y,to-from,h,look.accent);
        BitBlt(screen,0,0,r.right,r.bottom,dc,0,0,SRCCOPY);
        SelectObject(dc,old); DeleteObject(bmp); DeleteDC(dc);
        EndPaint(w,&ps); return 0;
    }
    return DefWindowProcW(w,m,a,b);
}
void show(HANDLE launcher,const std::filesystem::path& root) {
    std::wstring exe=(root/L"app"/L"veyra_qml_ui.exe").wstring();
    EnumWindows(window,reinterpret_cast<LPARAM>(&exe));
    if(found) return; // it is open already: this start only brings it to the front
    look=read();
    const HMODULE user=GetModuleHandleW(L"user32.dll");
    if(const auto aware=reinterpret_cast<BOOL(WINAPI*)(HANDLE)>(GetProcAddress(user,"SetProcessDpiAwarenessContext"))) aware(reinterpret_cast<HANDLE>(-4));
    POINT c{}; GetCursorPos(&c);
    const HMONITOR mon=MonitorFromPoint(c,MONITOR_DEFAULTTOPRIMARY);
    MONITORINFO mi{}; mi.cbSize=sizeof mi; if(!GetMonitorInfoW(mon,&mi)) return;
    if(HDC dc=GetDC(nullptr)) { scale=GetDeviceCaps(dc,LOGPIXELSX)/96.0; ReleaseDC(nullptr,dc); }
    if(const auto dpi=reinterpret_cast<HRESULT(WINAPI*)(HMONITOR,int,UINT*,UINT*)>(GetProcAddress(LoadLibraryW(L"shcore.dll"),"GetDpiForMonitor"))) { UINT x=96,y=96; if(SUCCEEDED(dpi(mon,0,&x,&y))) scale=x/96.0; }
    const int cx=int(W*scale), cy=int(H*scale);
    WNDCLASSW wc{}; wc.lpfnWndProc=proc; wc.hInstance=GetModuleHandleW(nullptr); wc.lpszClassName=L"VeyraTogetherStart"; wc.hCursor=LoadCursorW(nullptr,IDC_APPSTARTING); wc.hIcon=LoadIconW(wc.hInstance,MAKEINTRESOURCEW(1));
    if(!RegisterClassW(&wc)) return;
    HWND w=CreateWindowExW(WS_EX_TOPMOST|WS_EX_TOOLWINDOW|WS_EX_NOACTIVATE,wc.lpszClassName,L"Veyra Together",WS_POPUP,mi.rcWork.left+(mi.rcWork.right-mi.rcWork.left-cx)/2,mi.rcWork.top+(mi.rcWork.bottom-mi.rcWork.top-cy)/2,cx,cy,nullptr,nullptr,wc.hInstance,nullptr);
    if(!w) return;
    if(const auto dwm=reinterpret_cast<HRESULT(WINAPI*)(HWND,DWORD,const void*,DWORD)>(GetProcAddress(LoadLibraryW(L"dwmapi.dll"),"DwmSetWindowAttribute"))) { const int round=2; dwm(w,33,&round,sizeof round); }
    begun=GetTickCount64();
    ShowWindow(w,SW_SHOWNOACTIVATE); UpdateWindow(w);
    SetTimer(w,1,STEP,nullptr);
    ULONGLONG looked=0;
    bool above=true; // over the folder it was started from; but not over what the person turns to next
    // it goes when Veyra is up, when the start has failed, and after a minute at the latest
    while(GetTickCount64()-begun<60000) {
        if(WaitForSingleObject(launcher,0)==WAIT_OBJECT_0) break;
        MsgWaitForMultipleObjects(1,&launcher,FALSE,STEP,QS_ALLINPUT);
        MSG m; while(PeekMessageW(&m,nullptr,0,0,PM_REMOVE)) { TranslateMessage(&m); DispatchMessageW(&m); }
        if(GetTickCount64()-looked<80) continue;
        looked=GetTickCount64();
        if(above && looked-begun>3000) { above=false; SetWindowPos(w,HWND_NOTOPMOST,0,0,0,0,SWP_NOMOVE|SWP_NOSIZE|SWP_NOACTIVATE); }
        EnumWindows(window,reinterpret_cast<LPARAM>(&exe));
        if(found) break;
    }
    DestroyWindow(w);
}
}

int WINAPI wWinMain(HINSTANCE,HINSTANCE,PWSTR tail,int) {
    wchar_t path[32768]{};
    DWORD n=GetModuleFileNameW(nullptr,path,32768);
    if(!n || n>=32768) return 1;
    auto root=std::filesystem::path(path).parent_path();
    auto launcher=root/L"VeyraPortable.exe";
    std::wstring args=tail;
    // 16.3: "--after 1234", a restart (Plugin.cpp): first let the Veyra that asked for it
    // go. It may be finishing a recording, so after 30 seconds it is left alone, not ended.
    if(args.rfind(L"--after ",0)==0) {
        wchar_t* rest=nullptr;
        const DWORD pid=wcstoul(args.c_str()+8,&rest,10);
        if(HANDLE old=pid?OpenProcess(SYNCHRONIZE,FALSE,pid):nullptr) {
            WaitForSingleObject(old,30000);
            CloseHandle(old);
        }
        while(*rest==L' ') ++rest;
        args=std::wstring(rest);
        // what the first start chose is inherited; the choice may be another one now
        if(GetEnvironmentVariableW(L"VEYRA_TOGETHER_DRAW",nullptr,0)) {
            SetEnvironmentVariableW(L"QT_QUICK_BACKEND",nullptr);
            SetEnvironmentVariableW(L"VEYRA_UI_RHI",nullptr);
        }
        // 17.1: Veyra keeps its compiled screens in a folder of their own for every set of
        // screens. It does not choose one when it finds a folder here: after an update it
        // filled the old folder and at the next start did all the work a second time.
        SetEnvironmentVariableW(L"QML_DISK_CACHE_PATH",nullptr);
    }
    std::wstring cmd=L"\""+launcher.wstring()+L"\" "+args;
    std::string mode;
    n=GetEnvironmentVariableW(L"LOCALAPPDATA",path,32768);
    if(n && n<32768) {
        std::ifstream in(std::filesystem::path(path)/L"VeyraTogether"/L"ui-backend.txt");
        char value[16]{};
        if(in.getline(value,sizeof value)) mode=value;
    }
    // Only affect this launch and its descendants. No system configuration changes.
    if(!GetEnvironmentVariableW(L"QT_QUICK_BACKEND",nullptr,0)) {
        SetEnvironmentVariableW(L"VEYRA_TOGETHER_DRAW",L"1");
        if(mode=="software") {
            SetEnvironmentVariableW(L"VEYRA_UI_RHI",nullptr);
            SetEnvironmentVariableW(L"QT_QUICK_BACKEND",L"software");
        } else {
            SetEnvironmentVariableW(L"VEYRA_UI_RHI",mode=="d3d12"?L"d3d12":L"d3d11");
        }
    }
    STARTUPINFOW si{}; si.cb=sizeof(si);
    PROCESS_INFORMATION pi{};
    if(!CreateProcessW(launcher.c_str(),cmd.data(),nullptr,nullptr,FALSE,0,nullptr,nullptr,&si,&pi)){
        MessageBoxW(nullptr,L"Cannot start VeyraPortable.exe. Extract the complete ZIP into a new folder.",L"Veyra Together",MB_OK|MB_ICONERROR);
        return 2;
    }
    CloseHandle(pi.hThread);
    if(!GetEnvironmentVariableW(L"VEYRA_TOGETHER_NOSPLASH",nullptr,0)) splash::show(pi.hProcess,root);
    WaitForSingleObject(pi.hProcess,INFINITE);
    DWORD code=1;
    GetExitCodeProcess(pi.hProcess,&code);
    CloseHandle(pi.hProcess);
    return int(code);
}
