// SPDX-License-Identifier: GPL-3.0-only
// 14.2: the icon near the clock that hears a friend's call while Veyra is
// closed. All of it is in VeyraLink.dll (studio/source/bell.go); this file
// only gives it a process of its own, with a name and an icon.
#include <windows.h>
#include <string>

int WINAPI wWinMain(HINSTANCE,HINSTANCE,PWSTR,int) {
    wchar_t path[32768]{};
    DWORD n=GetModuleFileNameW(nullptr,path,32768);
    if(!n || n>=32768) return 1;
    std::wstring dll(path,n);
    const auto cut=dll.find_last_of(L'\\');
    if(cut==std::wstring::npos) return 1;
    dll.replace(cut+1,std::wstring::npos,L"VeyraLink.dll");
    // The menu near the clock is sharp on any screen.
    SetProcessDpiAwarenessContext(DPI_AWARENESS_CONTEXT_PER_MONITOR_AWARE_V2);
    SetErrorMode(SEM_FAILCRITICALERRORS); // it runs by itself: no error windows
    HMODULE lib=LoadLibraryExW(dll.c_str(),nullptr,LOAD_WITH_ALTERED_SEARCH_PATH);
    if(!lib) return 2;
    const auto bell=reinterpret_cast<int(*)()>(GetProcAddress(lib,"VeyraBell"));
    return bell?bell():3;
}
