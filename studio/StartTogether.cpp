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
    WaitForSingleObject(pi.hProcess,INFINITE);
    DWORD code=1;
    GetExitCodeProcess(pi.hProcess,&code);
    CloseHandle(pi.hProcess);
    return int(code);
}
