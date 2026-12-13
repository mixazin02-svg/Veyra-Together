// SPDX-License-Identifier: GPL-3.0-only
// Only a local TS pipe is accepted. No demuxer probing or external URLs.
#include <windows.h>
#include <stdio.h>
#include <stdlib.h>
#include <stdint.h>
#include <libavformat/avformat.h>
#include <libavcodec/avcodec.h>
#include <libavutil/hwcontext.h>
#include <libswscale/swscale.h>

static HWND win;
static SRWLOCK lock=SRWLOCK_INIT;
static uint8_t *front;
static int width,height,hw,verify;
static LONG pending,received,skipped,painted;
static int input(void *unused,uint8_t *data,int size){
    DWORD n=0;
    return ReadFile(GetStdHandle(STD_INPUT_HANDLE),data,size,&n,NULL)&&n?(int)n:AVERROR_EOF;
}
static enum AVPixelFormat choose(AVCodecContext *ctx,const enum AVPixelFormat *p){
    for(const enum AVPixelFormat *q=p;*q!=AV_PIX_FMT_NONE;q++)if(*q==AV_PIX_FMT_D3D11)return *q;
    return avcodec_default_get_format(ctx,p);
}
static DWORD WINAPI decode(void *unused){
    AVFormatContext *fmt=avformat_alloc_context();
    AVIOContext *io=avio_alloc_context(av_malloc(32768),32768,0,NULL,input,NULL,NULL);
    if(!fmt||!io)return 1;
    fmt->pb=io;
    fmt->flags|=AVFMT_FLAG_CUSTOM_IO;
    fmt->max_streams=8;
    if(avformat_open_input(&fmt,NULL,av_find_input_format("mpegts"),NULL)<0)return 2;
    AVPacket *pkt=av_packet_alloc();
    AVFrame *f=av_frame_alloc(),*cpu=av_frame_alloc();
    AVCodecContext *c=NULL;
    struct SwsContext *scale=NULL;
    int stream=-1;
    uint8_t *back=NULL;
    while(av_read_frame(fmt,pkt)>=0){
        if(!c){
            AVCodecParameters *par=fmt->streams[pkt->stream_index]->codecpar;
            if(par->codec_id!=AV_CODEC_ID_H264&&par->codec_id!=AV_CODEC_ID_HEVC&&par->codec_id!=AV_CODEC_ID_AV1){av_packet_unref(pkt);continue;}
            const AVCodec *codec=avcodec_find_decoder(par->codec_id);
            if(!codec)return 3;
            c=avcodec_alloc_context3(codec);
            if(!c||avcodec_parameters_to_context(c,par)<0)return 4;
            c->max_pixels=2048*1152;c->thread_count=4;c->thread_type=FF_THREAD_SLICE;c->flags|=AV_CODEC_FLAG_LOW_DELAY;
            if(hw&&av_hwdevice_ctx_create(&c->hw_device_ctx,AV_HWDEVICE_TYPE_D3D11VA,NULL,NULL,0)>=0)c->get_format=choose;
            if(avcodec_open2(c,codec,NULL)<0)return 5;
            stream=pkt->stream_index;
        }
        int sent=pkt->stream_index==stream?avcodec_send_packet(c,pkt):-1;
        av_packet_unref(pkt);
        if(sent<0)continue;
        while(avcodec_receive_frame(c,f)==0){
            AVFrame *v=f;
            if(f->format==AV_PIX_FMT_D3D11){
                av_frame_unref(cpu);
                if(av_hwframe_transfer_data(cpu,f,0)<0)return 6;
                v=cpu;
            }
            int w=v->width,h=v->height;
            if(w<2||h<2||w>1920||h>1080)return 7;
            scale=sws_getCachedContext(scale,w,h,v->format,w,h,AV_PIX_FMT_BGRA,SWS_FAST_BILINEAR,NULL,NULL,NULL);
            if(!back)back=av_malloc(1920*1080*4+64);
            if(!scale||!back)return 8;
            uint8_t *planes[4]={back};
            int stride[4]={w*4};
            if(sws_scale(scale,(const uint8_t *const *)v->data,v->linesize,0,h,planes,stride)!=h)return 9;
            av_frame_unref(f);
            AcquireSRWLockExclusive(&lock);
            uint8_t *old=front;front=back;back=old;width=w;height=h;
            ReleaseSRWLockExclusive(&lock);
            InterlockedIncrement(&received);
            if(!InterlockedExchange(&pending,1))PostMessageW(win,WM_APP+1,0,0);
            else InterlockedIncrement(&skipped);
        }
    }
    return received?0:10;
}
static LRESULT CALLBACK windowProc(HWND w,UINT m,WPARAM key,LPARAM lp){
    static RECT prev;
    static int full;
    switch(m){
    case WM_KEYDOWN:
        if(lp&(1L<<30))return 0;
        if(key=='Q'){DestroyWindow(w);return 0;}
        if(key!='F'&&!(key==VK_ESCAPE&&full))break;
        if(!full){
            MONITORINFO mi={sizeof(mi)};
            GetMonitorInfoW(MonitorFromWindow(w,MONITOR_DEFAULTTONEAREST),&mi);
            GetWindowRect(w,&prev);
            SetWindowLongW(w,GWL_STYLE,WS_POPUP|WS_VISIBLE);
            RECT r=mi.rcMonitor;
            SetWindowPos(w,HWND_TOP,r.left,r.top,r.right-r.left,r.bottom-r.top,SWP_FRAMECHANGED);
        }else{
            SetWindowLongW(w,GWL_STYLE,WS_OVERLAPPEDWINDOW|WS_VISIBLE);
            SetWindowPos(w,HWND_TOP,prev.left,prev.top,prev.right-prev.left,prev.bottom-prev.top,SWP_FRAMECHANGED);
        }
        full=!full;return 0;
    case WM_APP+1: InvalidateRect(w,NULL,FALSE);return 0;
    case WM_PAINT:{
        PAINTSTRUCT ps;HDC dc=BeginPaint(w,&ps);
        RECT r;GetClientRect(w,&r);
        AcquireSRWLockShared(&lock);
        if(front&&r.right&&r.bottom){
            int x=r.right,y=r.bottom;
            if(x*height>y*width)x=y*width/height;else y=x*height/width;
            BITMAPINFO b={0};b.bmiHeader.biSize=sizeof(BITMAPINFOHEADER);
            b.bmiHeader.biWidth=width;b.bmiHeader.biHeight=-height;b.bmiHeader.biPlanes=1;b.bmiHeader.biBitCount=32;
            int left=(r.right-x)/2,top=(r.bottom-y)/2;
            if(StretchDIBits(dc,left,top,x,y,0,0,width,height,front,&b,DIB_RGB_COLORS,SRCCOPY)>0)painted++;
            ExcludeClipRect(dc,left,top,left+x,top+y);
        }
        InterlockedExchange(&pending,0);
        ReleaseSRWLockShared(&lock);
        FillRect(dc,&r,GetStockObject(BLACK_BRUSH));
        EndPaint(w,&ps);return 0;
    }
    case WM_DESTROY:PostQuitMessage(0);return 0;
    }
    return DefWindowProcW(w,m,key,lp);
}
int main(int argc,char **argv){
    hw=argc>1&&!strcmp(argv[1],"gpu");
    verify=argc>1&&!strcmp(argv[1],"check");
    SetProcessDPIAware();
    WNDCLASSW wc={0};wc.lpfnWndProc=windowProc;wc.hInstance=GetModuleHandleW(NULL);
    wc.hCursor=LoadCursor(NULL,IDC_ARROW);wc.lpszClassName=L"TogetherVideo8";
    if(!RegisterClassW(&wc))return 11;
    win=CreateWindowW(wc.lpszClassName,L"Veyra Together 8   |   F - Fullscreen    Q - Exit",WS_OVERLAPPEDWINDOW|WS_VISIBLE,CW_USEDEFAULT,CW_USEDEFAULT,1280,760,NULL,NULL,wc.hInstance,NULL);
    if(!win)return 12;
    HANDLE t=CreateThread(NULL,0,decode,NULL,0,NULL);
    if(!t)return 13;
    for(;;){
        DWORD res=MsgWaitForMultipleObjects(1,&t,FALSE,INFINITE,QS_ALLINPUT);
        if(res==WAIT_OBJECT_0){
            DWORD code=1;GetExitCodeThread(t,&code);
            InvalidateRect(win,NULL,FALSE);UpdateWindow(win);
            if(verify)fprintf(stderr,"decoded=%ld painted=%ld superseded=%ld\n",received,painted,skipped);
            return verify&&(!painted||received<10)?14:(int)code;
        }
        if(res==WAIT_FAILED)return 15;
        MSG msg;
        while(PeekMessageW(&msg,NULL,0,0,PM_REMOVE)){
            if(msg.message==WM_QUIT)return 0;
            TranslateMessage(&msg);DispatchMessageW(&msg);
        }
    }
}
