// SPDX-License-Identifier: GPL-3.0-only
// Apply the UI preference before Veyra creates its Qt application.
#include <windows.h>
#include <string>
#include <fstream>
#include <filesystem>

int WINAPI wWinMain(HINSTANCE,HINSTANCE,PWSTR tail,int) {
    wchar_t path[32768]{};
    DWORD n=GetModuleFileNameW(nullptr,path,32768);
    if(!n || n>=32768) return 1;
    auto root=std::filesystem::path(path).parent_path();
    auto launcher=root/L"VeyraPortable.exe";
    std::wstring cmd=L"\""+launcher.wstring()+L"\" "+tail;
    std::string mode;
    n=GetEnvironmentVariableW(L"LOCALAPPDATA",path,32768);
    if(n && n<32768) {
        std::ifstream in(std::filesystem::path(path)/L"VeyraTogether"/L"ui-backend.txt");
        char value[16]{};
        if(in.getline(value,sizeof value)) mode=value;
    }
    // Only affect this launch and its descendants. No system configuration changes.
    if(!GetEnvironmentVariableW(L"QT_QUICK_BACKEND",nullptr,0)) {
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
    WaitForSingleObject(pi.hProcess,INFINITE);
    DWORD code=1;
    GetExitCodeProcess(pi.hProcess,&code);
    CloseHandle(pi.hProcess);
    return int(code);
}
