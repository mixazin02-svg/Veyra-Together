// SPDX-License-Identifier: GPL-3.0-only
// Test producer for the Veyra virtual camera queue (protocol 2): the same
// names and layout Veyra uses, a moving NV12 pattern at a fixed rate. Used by
// check9.ps1 to test "VTEncode vcam:<pid>" on a machine without a running
// Veyra. Usage: VTFakeCam <width> <height> <fps> <seconds>
#include <windows.h>
#include <stdio.h>
#include <stdint.h>
#include <stdlib.h>
#include <string.h>

static uint64_t now100(void){
    LARGE_INTEGER c,f;QueryPerformanceCounter(&c);QueryPerformanceFrequency(&f);
    const uint64_t a=(uint64_t)c.QuadPart,u=(uint64_t)f.QuadPart;
    return a/u*10000000ull+a%u*10000000ull/u;
}
static void put32(uint8_t *p,uint32_t v){memcpy(p,&v,4);}
static void put64(uint8_t *p,uint64_t v){memcpy(p,&v,8);}
int main(int argc,char **argv){
    if(argc!=5)return 2;
    const uint32_t w=(uint32_t)atoi(argv[1]),h=(uint32_t)atoi(argv[2]);
    const int fps=atoi(argv[3]),seconds=atoi(argv[4]);
    if(w<16||h<16||(w|h)&1||w>4096||h>4096||fps<1||fps>240||seconds<1)return 2;
    const uint32_t size=w*h*3/2,stride=(size+63)&~31u,total=224+6*stride;
    HANDLE lock=CreateMutexW(NULL,FALSE,L"Local\\VeyraVirtualCameraFrameMutexV2");
    SetLastError(0);
    HANDLE map=CreateFileMappingW(INVALID_HANDLE_VALUE,NULL,PAGE_READWRITE,0,total,L"Local\\VeyraVirtualCameraVideoV2");
    if(!lock||!map||GetLastError()==ERROR_ALREADY_EXISTS){fprintf(stderr,"queue exists or cannot be created\n");return 3;}
    uint8_t *p=MapViewOfFile(map,FILE_MAP_ALL_ACCESS,0,0,0);
    if(!p)return 4;
    memset(p,0,224);
    for(int i=0;i<6;i++)put32(p+12+4*i,224+i*stride);
    put32(p+40,w);put32(p+44,h);put64(p+48,10000000ull/fps);
    put32(p+56,0x56595241u);put32(p+60,2);put32(p+64,GetCurrentProcessId());
    put32(p+68,GetTickCount());put32(p+8,1);
    printf("%lu\n",GetCurrentProcessId());fflush(stdout);
    timeBeginPeriod(1);
    const uint64_t interval=10000000ull/fps,begin=now100();
    for(uint64_t n=1;;n++){
        const uint64_t due=begin+n*interval;
        for(uint64_t t;(t=now100())<due;)Sleep((DWORD)((due-t)/10000>1?(due-t)/10000-1:0));
        if(now100()-begin>(uint64_t)seconds*10000000ull)break;
        if(WaitForSingleObject(lock,15)!=WAIT_OBJECT_0)continue;
        put32(p+72,1);
        uint8_t *slot=p+224+(n%6)*stride;
        put64(slot+8,0);
        uint8_t *y=slot+32,*uv=y+(size_t)w*h;
        const uint32_t bar=(uint32_t)(n*8%w);
        for(uint32_t r=0;r<h;r++)for(uint32_t c=0;c<w;c++)y[(size_t)r*w+c]=(uint8_t)((c>=bar&&c<bar+32)?235:16+((r+c+n)&127));
        for(uint32_t r=0;r<h/2;r++)for(uint32_t c=0;c<w;c+=2){uv[(size_t)r*w+c]=(uint8_t)(128+(r&63));uv[(size_t)r*w+c+1]=(uint8_t)(128-(c&63));}
        put64(slot,begin+n*interval);put64(slot+16,now100());put64(slot+8,n);
        put64(p+80,n);put32(p+68,GetTickCount());put32(p+72,0);put32(p+8,2);
        ReleaseMutex(lock);
    }
    put32(p+8,3);
    UnmapViewOfFile(p);CloseHandle(map);CloseHandle(lock);
    return 0;
}
