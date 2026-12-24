// SPDX-License-Identifier: GPL-3.0-only
// Only a local pipe is accepted: MPEG-TS, or raw H.264 Annex-B when the
// second argument is "h264" (Native RTP, 9.3.1: the bridge ends every frame
// with an AUD so the parser releases it at once). No probing or URLs.
// Modes: "cpu" software decode; "gpu" D3D11VA decode presented on the GPU
// (D3D11 video processor NV12/P010 -> BGRA into a flip-model swapchain with
// one queued frame, the newest decoded frame wins); "gdi" D3D11VA decode with
// the earlier CPU copy and GDI painting; "check"/"checkgpu" are self-tests.
// Any GPU presentation failure falls back to the CPU copy and GDI painting.
// 13.0 "pace" (GPU path): smooth showing. Up to two decoded frames wait and
// leave one per screen refresh, so a network burst no longer replaces frames
// unseen; a queue that stays full for half a second drops one to catch up.
// 14.1: a frame the processor had to decode is lifted to the GPU and shown the
// same way, and the turn to present is kept until a frame uses it (render).
// 16.1 "eye=<event>": while the bridge holds that event set (the response test,
// response.go), a line "VT9E <time> <changed> <of>" follows every shown frame:
// how many points of the picture differ from the frame before.
// Once a second a line "VT9 ..." with counters and decode->present latency
// percentiles is written to stderr.
#define COBJMACROS
#define INITGUID
#include <windows.h>
#include <initguid.h>
#include <d3d11.h>
#include <dxgi1_3.h>
#include <stdio.h>
#include <stdlib.h>
#include <stdint.h>
#include <libavformat/avformat.h>
#include <libavcodec/avcodec.h>
#include <libavutil/hwcontext.h>
#include <libavutil/hwcontext_d3d11va.h>
#include <libswscale/swscale.h>

static HWND win;
static SRWLOCK lock=SRWLOCK_INIT;
static uint8_t *front;
static int width,height,hw,gpu,verify;
static const char *container="mpegts";
static LONG pending,received,skipped,painted,presented,fallbacks,lateTurns,lifted;

/* ---- GPU presentation ---- */
static AVBufferRef *device;            /* D3D11VA device shared by decoder and presenter */
static AVD3D11VADeviceContext *dx;
static IDXGISwapChain1 *chain;
static HANDLE waitable,fresh,quit;
static ID3D11VideoProcessor *proc;
static ID3D11VideoProcessorEnumerator *procEnum;
static int procW,procH,procFmt,outW,outH;
static volatile LONG resized,gpuDead;
static SRWLOCK latestLock=SRWLOCK_INIT;
static AVFrame *queue[2];              /* decoded D3D11 frames not yet presented, oldest first */
static int64_t queueAt[2];
static int queued,pace,fullFor;        /* pace: two frames wait (13.0); else the newest wins */

static int64_t micros(void){
    LARGE_INTEGER t,f;QueryPerformanceCounter(&t);QueryPerformanceFrequency(&f);
    return (int64_t)(t.QuadPart*(1000000.0/f.QuadPart));
}
/* decode -> present latency (µs) of the last second, for percentiles */
#define SAMPLES 1024
static int64_t samples[SAMPLES];
static LONG sampleCount;
static SRWLOCK sampleLock=SRWLOCK_INIT;
static void sample(int64_t us){
    AcquireSRWLockExclusive(&sampleLock);
    if(sampleCount<SAMPLES)samples[sampleCount++]=us;
    ReleaseSRWLockExclusive(&sampleLock);
}
static int cmp64(const void *a,const void *b){int64_t x=*(const int64_t*)a,y=*(const int64_t*)b;return x<y?-1:x>y;}
/* 13.0: decode time (packet in -> frame out) and the gap between two shown
   frames, each kept like the latency samples for one second */
typedef struct{int64_t v[SAMPLES];LONG n;SRWLOCK lock;}samples_t;
static samples_t decodeUs={.lock=SRWLOCK_INIT},gapUs={.lock=SRWLOCK_INIT};
static void keep(samples_t *s,int64_t us){
    AcquireSRWLockExclusive(&s->lock);
    if(s->n<SAMPLES)s->v[s->n++]=us;
    ReleaseSRWLockExclusive(&s->lock);
}
static void pct(samples_t *s,double *p50,double *p95){
    int64_t copy[SAMPLES];int n;
    AcquireSRWLockExclusive(&s->lock);
    n=s->n;memcpy(copy,s->v,n*sizeof(int64_t));s->n=0;
    ReleaseSRWLockExclusive(&s->lock);
    *p50=*p95=0;
    if(n){qsort(copy,n,sizeof(int64_t),cmp64);*p50=copy[n*50/100]/1000.0;*p95=copy[n*95/100]/1000.0;}
}
static volatile LONG64 lastShownAt;
static void shownNow(void){
    const int64_t now=micros(),prev=InterlockedExchange64(&lastShownAt,now);
    if(prev&&now-prev<1000000)keep(&gapUs,now-prev);
}
/* title bar: shown frames per second and median latency, set on the window thread */
static volatile LONG titleFps,titleP50x10;
static LONG lastShown;
static void report(const char *tag){
    int64_t copy[SAMPLES];int n;
    AcquireSRWLockExclusive(&sampleLock);
    n=sampleCount;memcpy(copy,samples,n*sizeof(int64_t));sampleCount=0;
    ReleaseSRWLockExclusive(&sampleLock);
    double p50=0,p95=0,p99=0;
    if(n){
        qsort(copy,n,sizeof(int64_t),cmp64);
        p50=copy[n*50/100]/1000.0;p95=copy[n*95/100]/1000.0;p99=copy[n*99/100]/1000.0;
    }
    {
        LONG shown=gpu&&!gpuDead?presented:painted;
        InterlockedExchange(&titleFps,shown-lastShown);lastShown=shown;
        InterlockedExchange(&titleP50x10,(LONG)(p50*10+.5));
        if(win)PostMessageW(win,WM_APP+2,0,0);
    }
    double d50,d95,g50,g95;
    pct(&decodeUs,&d50,&d95);pct(&gapUs,&g50,&g95);
    fprintf(stderr,"VT9 %s path=%s pace=%d decoded=%ld shown=%ld superseded=%ld fallbacks=%ld p50=%.2f p95=%.2f p99=%.2f dec50=%.2f dec95=%.2f gap50=%.2f gap95=%.2f late=%ld soft=%ld\n",
        tag,gpu&&!gpuDead?"gpu":"cpu",pace&&gpu&&!gpuDead,received,gpu&&!gpuDead?presented:painted,skipped,fallbacks,p50,p95,p99,d50,d95,g50,g95,lateTurns,lifted);
    fflush(stderr);
}

/* 16.1: the response test. The event is the bridge's; without it, or while it
   is not set, a frame costs one wait of zero length and nothing else. The
   brightness of every fourth point in both directions is kept from one frame
   to the next. The time is that of the frame on the screen, taken before. */
#define EYE_W (2560/4)
#define EYE_H (1440/4)
#define EYE_STEP 8
static HANDLE eye;
static uint8_t eyeWas[EYE_W*EYE_H];
static int eyeW,eyeH;
static int eyeOpen(void){
    if(eye&&WaitForSingleObject(eye,0)==WAIT_OBJECT_0)return 1;
    eyeW=eyeH=0;
    return 0;
}
/* f lies in ordinary memory: NV12, P010 or planar YUV, the brightness first */
static void eyeLook(const AVFrame *f,int64_t at){
    const int deep=f->format==AV_PIX_FMT_P010LE||f->format==AV_PIX_FMT_P016LE;
    if(!deep&&f->format!=AV_PIX_FMT_NV12&&f->format!=AV_PIX_FMT_YUV420P&&f->format!=AV_PIX_FMT_YUVJ420P)return;
    const int w=f->width/4,h=f->height/4,first=w!=eyeW||h!=eyeH;
    if(w<1||h<1||w>EYE_W||h>EYE_H)return;
    int changed=0;
    uint8_t *was=eyeWas;
    for(int y=0;y<h;y++){
        const uint8_t *row=f->data[0]+(ptrdiff_t)y*4*f->linesize[0]+deep; /* P010: the high byte */
        for(int x=0;x<w;x++,was++){
            const uint8_t v=row[x<<(2+deep)];
            const int d=v-*was;
            changed+=d>=EYE_STEP||d<=-EYE_STEP;
            *was=v;
        }
    }
    eyeW=w;eyeH=h;
    if(!first){fprintf(stderr,"VT9E %lld %d %d\n",(long long)at,changed,w*h);fflush(stderr);}
}
static void eyeLookGPU(AVFrame *f,int64_t at){
    AVFrame *cpu=av_frame_alloc();
    if(cpu&&av_hwframe_transfer_data(cpu,f,0)==0){cpu->width=f->width;cpu->height=f->height;eyeLook(cpu,at);}
    av_frame_free(&cpu);
}

static void dxLock(void){dx->lock(dx->lock_ctx);}
static void dxUnlock(void){dx->unlock(dx->lock_ctx);}
static void releaseProcessor(void){
    if(proc){ID3D11VideoProcessor_Release(proc);proc=NULL;}
    if(procEnum){ID3D11VideoProcessorEnumerator_Release(procEnum);procEnum=NULL;}
}
static void releaseChain(void){
    releaseProcessor();
    if(waitable){CloseHandle(waitable);waitable=NULL;}
    if(chain){IDXGISwapChain1_Release(chain);chain=NULL;}
}
static int createChain(void){
    IDXGIDevice *dev=NULL;IDXGIAdapter *adapter=NULL;IDXGIFactory2 *factory=NULL;
    HRESULT r=ID3D11Device_QueryInterface(dx->device,&IID_IDXGIDevice,(void**)&dev);
    if(SUCCEEDED(r))r=IDXGIDevice_GetAdapter(dev,&adapter);
    if(SUCCEEDED(r))r=IDXGIAdapter_GetParent(adapter,&IID_IDXGIFactory2,(void**)&factory);
    if(SUCCEEDED(r)){
        DXGI_SWAP_CHAIN_DESC1 d={0};
        d.Format=DXGI_FORMAT_B8G8R8A8_UNORM;d.SampleDesc.Count=1;
        d.BufferUsage=DXGI_USAGE_RENDER_TARGET_OUTPUT;d.BufferCount=2;
        d.Scaling=DXGI_SCALING_STRETCH;d.SwapEffect=DXGI_SWAP_EFFECT_FLIP_DISCARD;
        d.AlphaMode=DXGI_ALPHA_MODE_IGNORE;d.Flags=DXGI_SWAP_CHAIN_FLAG_FRAME_LATENCY_WAITABLE_OBJECT;
        dxLock();
        r=IDXGIFactory2_CreateSwapChainForHwnd(factory,(IUnknown*)dx->device,win,&d,NULL,NULL,&chain);
        dxUnlock();
        if(SUCCEEDED(r))IDXGIFactory2_MakeWindowAssociation(factory,win,DXGI_MWA_NO_ALT_ENTER);
    }
    if(factory)IDXGIFactory2_Release(factory);
    if(adapter)IDXGIAdapter_Release(adapter);
    if(dev)IDXGIDevice_Release(dev);
    if(FAILED(r)||!chain)return 0;
    IDXGISwapChain2 *two=NULL;
    if(SUCCEEDED(IDXGISwapChain1_QueryInterface(chain,&IID_IDXGISwapChain2,(void**)&two))){
        IDXGISwapChain2_SetMaximumFrameLatency(two,1);
        waitable=IDXGISwapChain2_GetFrameLatencyWaitableObject(two);
        IDXGISwapChain2_Release(two);
    }
    return 1;
}
static int backbufferSize(int *w,int *h){
    DXGI_SWAP_CHAIN_DESC1 d;
    if(FAILED(IDXGISwapChain1_GetDesc1(chain,&d)))return 0;
    *w=(int)d.Width;*h=(int)d.Height;return *w>0&&*h>0;
}
static int ensureProcessor(int w,int h,int fmt){
    int bw,bh;
    if(!backbufferSize(&bw,&bh))return 0;
    if(proc&&procW==w&&procH==h&&procFmt==fmt&&outW==bw&&outH==bh)return 1;
    releaseProcessor();
    D3D11_VIDEO_PROCESSOR_CONTENT_DESC c={0};
    c.InputFrameFormat=D3D11_VIDEO_FRAME_FORMAT_PROGRESSIVE;
    c.InputWidth=w;c.InputHeight=h;c.OutputWidth=bw;c.OutputHeight=bh;
    c.InputFrameRate.Numerator=60;c.InputFrameRate.Denominator=1;
    c.OutputFrameRate=c.InputFrameRate;
    c.Usage=D3D11_VIDEO_USAGE_OPTIMAL_SPEED;
    if(FAILED(ID3D11VideoDevice_CreateVideoProcessorEnumerator(dx->video_device,&c,&procEnum)))return 0;
    if(FAILED(ID3D11VideoDevice_CreateVideoProcessor(dx->video_device,procEnum,0,&proc))){releaseProcessor();return 0;}
    procW=w;procH=h;procFmt=fmt;outW=bw;outH=bh;
    return 1;
}
/* Convert and scale one decoded texture slice into the back buffer and present it. */
static int present(AVFrame *f){
    if(InterlockedExchange(&resized,0)&&chain){
        releaseProcessor();
        dxLock();
        HRESULT r=IDXGISwapChain1_ResizeBuffers(chain,0,0,0,DXGI_FORMAT_UNKNOWN,DXGI_SWAP_CHAIN_FLAG_FRAME_LATENCY_WAITABLE_OBJECT);
        dxUnlock();
        if(FAILED(r))return 0;
    }
    ID3D11Texture2D *tex=(ID3D11Texture2D*)f->data[0];
    const UINT slice=(UINT)(intptr_t)f->data[1];
    D3D11_TEXTURE2D_DESC td;ID3D11Texture2D_GetDesc(tex,&td);
    int ok=0;
    ID3D11Texture2D *back=NULL;
    ID3D11VideoProcessorInputView *iv=NULL;
    ID3D11VideoProcessorOutputView *ov=NULL;
    dxLock();
    if(!ensureProcessor(f->width,f->height,(int)td.Format))goto done;
    if(FAILED(IDXGISwapChain1_GetBuffer(chain,0,&IID_ID3D11Texture2D,(void**)&back)))goto done;
    D3D11_VIDEO_PROCESSOR_INPUT_VIEW_DESC id={0};
    id.ViewDimension=D3D11_VPIV_DIMENSION_TEXTURE2D;id.Texture2D.ArraySlice=slice;
    if(FAILED(ID3D11VideoDevice_CreateVideoProcessorInputView(dx->video_device,(ID3D11Resource*)tex,procEnum,&id,&iv)))goto done;
    D3D11_VIDEO_PROCESSOR_OUTPUT_VIEW_DESC od={0};
    od.ViewDimension=D3D11_VPOV_DIMENSION_TEXTURE2D;
    if(FAILED(ID3D11VideoDevice_CreateVideoProcessorOutputView(dx->video_device,(ID3D11Resource*)back,procEnum,&od,&ov)))goto done;
    /* Letterbox: keep the stream's aspect inside the window. */
    int x=outW,y=outH;
    if((int64_t)x*f->height>(int64_t)y*f->width)x=(int)((int64_t)y*f->width/f->height);else y=(int)((int64_t)x*f->height/f->width);
    RECT dst={(outW-x)/2,(outH-y)/2,(outW-x)/2+x,(outH-y)/2+y},src={0,0,f->width,f->height},all={0,0,outW,outH};
    D3D11_VIDEO_COLOR black={0};black.RGBA.A=1.0f;
    D3D11_VIDEO_PROCESSOR_COLOR_SPACE in={0},out={0};
    in.YCbCr_Matrix=f->colorspace!=AVCOL_SPC_BT470BG&&f->colorspace!=AVCOL_SPC_SMPTE170M; /* 1 = BT.709 */
    in.Nominal_Range=f->color_range==AVCOL_RANGE_JPEG?D3D11_VIDEO_PROCESSOR_NOMINAL_RANGE_0_255:D3D11_VIDEO_PROCESSOR_NOMINAL_RANGE_16_235;
    out.RGB_Range=0;out.Nominal_Range=D3D11_VIDEO_PROCESSOR_NOMINAL_RANGE_0_255;
    ID3D11VideoContext *vc=dx->video_context;
    ID3D11VideoContext_VideoProcessorSetStreamColorSpace(vc,proc,0,&in);
    ID3D11VideoContext_VideoProcessorSetOutputColorSpace(vc,proc,&out);
    ID3D11VideoContext_VideoProcessorSetStreamFrameFormat(vc,proc,0,D3D11_VIDEO_FRAME_FORMAT_PROGRESSIVE);
    ID3D11VideoContext_VideoProcessorSetStreamSourceRect(vc,proc,0,TRUE,&src);
    ID3D11VideoContext_VideoProcessorSetStreamDestRect(vc,proc,0,TRUE,&dst);
    ID3D11VideoContext_VideoProcessorSetOutputTargetRect(vc,proc,TRUE,&all);
    ID3D11VideoContext_VideoProcessorSetOutputBackgroundColor(vc,proc,FALSE,&black);
    ID3D11VideoContext_VideoProcessorSetStreamAutoProcessingMode(vc,proc,0,FALSE);
    D3D11_VIDEO_PROCESSOR_STREAM stream={0};
    stream.Enable=TRUE;stream.pInputSurface=iv;
    if(FAILED(ID3D11VideoContext_VideoProcessorBlt(vc,proc,ov,0,1,&stream)))goto done;
    HRESULT r=IDXGISwapChain1_Present(chain,pace?1:0,0); /* pace: one frame per refresh */
    ok=SUCCEEDED(r)||r==DXGI_STATUS_OCCLUDED;
done:
    if(ov)ID3D11VideoProcessorOutputView_Release(ov);
    if(iv)ID3D11VideoProcessorInputView_Release(iv);
    if(back)ID3D11Texture2D_Release(back);
    dxUnlock();
    return ok;
}
/* Waits for the swapchain, then shows the newest frame: a frame decoded while
   the previous one was still queued replaces it instead of adding latency.
   14.1: the waitable object counts turns: one is spent by a wait and comes
   back only when a presented frame leaves the queue. A wait that found no
   frame afterwards (an event left over from a frame already shown) used to
   lose the turn for good, and from then on every frame waited out the 100 ms:
   8 frames a second on the screen with 60 decoded. The turn is now kept until
   a frame is presented with it, and nobody waits without a frame. */
static DWORD WINAPI render(void *unused){
    HANDLE events[2]={quit,fresh};
    int turn=0;
    for(;;){
        if(WaitForMultipleObjects(2,events,FALSE,INFINITE)!=WAIT_OBJECT_0+1)return 0;
    again:
        if(gpuDead){
            if(chain){dxLock();releaseChain();dxUnlock();InvalidateRect(win,NULL,TRUE);}
            continue;
        }
        AcquireSRWLockShared(&latestLock);
        const int any=queued>0;
        ReleaseSRWLockShared(&latestLock);
        if(!any)continue;
        if(!chain){
            turn=0;
            if(!createChain()){InterlockedExchange(&gpuDead,1);InterlockedIncrement(&fallbacks);InvalidateRect(win,NULL,TRUE);continue;}
        }
        if(waitable&&!turn){
            const DWORD w=WaitForSingleObject(waitable,100);
            if(w==WAIT_OBJECT_0)turn=1;else InterlockedIncrement(&lateTurns);
        }
        AcquireSRWLockExclusive(&latestLock);
        AVFrame *f=queue[0],*late=NULL;int64_t at=queueAt[0];
        queue[0]=queue[1];queueAt[0]=queueAt[1];queue[1]=NULL;
        if(queued)queued--;
        /* 13.0: a frame still waiting after each refresh for half a second
           is a steady extra frame of delay, not a burst: drop it. */
        fullFor=queued?fullFor+1:0;
        if(fullFor>=30){late=queue[0];queue[0]=NULL;queued=0;fullFor=0;}
        ReleaseSRWLockExclusive(&latestLock);
        if(late){av_frame_free(&late);InterlockedIncrement(&skipped);}
        if(!f)continue;
        turn=0;
        if(present(f)){
            InterlockedIncrement(&presented);sample(micros()-at);shownNow();
            if(eyeOpen())eyeLookGPU(f,micros());
        }
        else{
            fprintf(stderr,"GPU presentation failed, continuing with CPU copy\n");
            InterlockedIncrement(&fallbacks);
            dxLock();releaseChain();dxUnlock();
            InterlockedExchange(&gpuDead,1);
            InvalidateRect(win,NULL,TRUE);
        }
        av_frame_free(&f);
        goto again;
    }
}
static void handOver(AVFrame *f){
    AVFrame *ref=av_frame_alloc();
    if(!ref||av_frame_ref(ref,f)<0){av_frame_free(&ref);return;}
    AcquireSRWLockExclusive(&latestLock);
    AVFrame *old=NULL;
    if(queued>=(pace?2:1)){old=queue[0];queue[0]=queue[1];queueAt[0]=queueAt[1];queue[1]=NULL;queued--;}
    queue[queued]=ref;queueAt[queued]=micros();queued++;
    ReleaseSRWLockExclusive(&latestLock);
    if(old){av_frame_free(&old);InterlockedIncrement(&skipped);}
    SetEvent(fresh);
}

/* 14.1: the driver may refuse a stream (hwaccel initialisation failed): FFmpeg
   then decodes it on the processor. Such a frame used to go to GDI painting,
   which the GPU window ignores, so the friend looked at nothing for the whole
   game. It is now copied to an NV12 texture and shown like the others. */
static AVFrame *lift(AVFrame *v){
    static AVBufferRef *pool;
    static struct SwsContext *conv;
    static AVFrame *nv;
    static int pw,ph;
    const int w=v->width,h=v->height;
    AVFrame *src=v;
    if(!device||(w|h)&1)return NULL;
    if(v->format!=AV_PIX_FMT_NV12){
        conv=sws_getCachedContext(conv,w,h,v->format,w,h,AV_PIX_FMT_NV12,SWS_POINT,NULL,NULL,NULL);
        if(!conv)return NULL;
        if(!nv||nv->width!=w||nv->height!=h){
            av_frame_free(&nv);
            nv=av_frame_alloc();
            if(!nv)return NULL;
            nv->format=AV_PIX_FMT_NV12;nv->width=w;nv->height=h;
            if(av_frame_get_buffer(nv,0)<0){av_frame_free(&nv);return NULL;}
        }
        if(sws_scale(conv,(const uint8_t *const *)v->data,v->linesize,0,h,nv->data,nv->linesize)!=h)return NULL;
        src=nv;
    }
    if(!pool||pw!=w||ph!=h){
        av_buffer_unref(&pool);
        pool=av_hwframe_ctx_alloc(device);
        if(!pool)return NULL;
        AVHWFramesContext *c=(AVHWFramesContext*)pool->data;
        c->format=AV_PIX_FMT_D3D11;c->sw_format=AV_PIX_FMT_NV12;c->width=w;c->height=h;
        ((AVD3D11VAFramesContext*)c->hwctx)->BindFlags=D3D11_BIND_RENDER_TARGET; /* what a video processor input needs */
        if(av_hwframe_ctx_init(pool)<0){av_buffer_unref(&pool);return NULL;}
        pw=w;ph=h;
    }
    AVFrame *out=av_frame_alloc();
    if(!out||av_hwframe_get_buffer(pool,out,0)<0||av_hwframe_transfer_data(out,src,0)<0){av_frame_free(&out);return NULL;}
    out->colorspace=v->colorspace;
    out->color_range=src==v?v->color_range:AVCOL_RANGE_MPEG; /* sws made it limited */
    if(InterlockedIncrement(&lifted)==1){fprintf(stderr,"the video card refused this stream, the processor decodes it\n");fflush(stderr);}
    return out;
}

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
    if(avformat_open_input(&fmt,NULL,av_find_input_format(container),NULL)<0)return 2;
    AVPacket *pkt=av_packet_alloc();
    AVFrame *f=av_frame_alloc(),*cpu=av_frame_alloc();
    AVCodecContext *c=NULL;
    struct SwsContext *scale=NULL;
    int stream=-1;
    uint8_t *back=NULL;
    int64_t lastReport=micros();
    unsigned noOutput=0;
    while(av_read_frame(fmt,pkt)>=0){
        /* Return failure if packets keep arriving but no frames decode. */
        if(++noOutput>120)return 15;
        if(!c){
            AVCodecParameters *par=fmt->streams[pkt->stream_index]->codecpar;
            if(par->codec_id!=AV_CODEC_ID_H264&&par->codec_id!=AV_CODEC_ID_HEVC&&par->codec_id!=AV_CODEC_ID_AV1){av_packet_unref(pkt);continue;}
            const AVCodec *codec=par->codec_id==AV_CODEC_ID_AV1&&gpu?avcodec_find_decoder_by_name("av1"):avcodec_find_decoder(par->codec_id);
            if(!codec)return 3;
            c=avcodec_alloc_context3(codec);
            if(!c||avcodec_parameters_to_context(c,par)<0)return 4;
            c->max_pixels=2560*1440;c->thread_count=4;c->thread_type=FF_THREAD_SLICE;c->flags|=AV_CODEC_FLAG_LOW_DELAY;
            if(hw){
                if(device)c->hw_device_ctx=av_buffer_ref(device);
                else av_hwdevice_ctx_create(&c->hw_device_ctx,AV_HWDEVICE_TYPE_D3D11VA,NULL,NULL,0);
                /* 14.1: plain Baseline (NVENC's name for it) carries nothing a
                   card cannot decode here, but FFmpeg refuses it by the name. */
                if(c->hw_device_ctx){c->get_format=choose;c->extra_hw_frames=3;c->hwaccel_flags|=AV_HWACCEL_FLAG_ALLOW_PROFILE_MISMATCH|AV_HWACCEL_FLAG_IGNORE_LEVEL;}
            }
            if(avcodec_open2(c,codec,NULL)<0)return 5;
            stream=pkt->stream_index;
        }
        const int64_t sentAt=micros();
        int sent=pkt->stream_index==stream?avcodec_send_packet(c,pkt):-1;
        av_packet_unref(pkt);
        if(sent<0)continue;
        while(avcodec_receive_frame(c,f)==0){
            noOutput=0;
            keep(&decodeUs,micros()-sentAt); /* low delay: one packet in, its frame out */
            InterlockedIncrement(&received);
            if(micros()-lastReport>=1000000){report("stat");lastReport=micros();}
            if(f->width<2||f->height<2||f->width>2560||f->height>1440)return 7;
            if(gpu&&!gpuDead&&f->format==AV_PIX_FMT_D3D11){
                handOver(f);
                av_frame_unref(f);
                continue;
            }
            if(gpu&&!gpuDead){
                AVFrame *up=lift(f);
                if(up){
                    handOver(up);
                    av_frame_free(&up);
                    av_frame_unref(f);
                    continue;
                }
                fprintf(stderr,"GPU presentation refused a processor frame, painting it\n");
                InterlockedExchange(&gpuDead,1);InterlockedIncrement(&fallbacks);
                SetEvent(fresh); /* the presenter gives the window back */
            }
            AVFrame *v=f;
            if(f->format==AV_PIX_FMT_D3D11){
                av_frame_unref(cpu);
                if(av_hwframe_transfer_data(cpu,f,0)<0)return 6;
                v=cpu;
            }
            const int64_t start=micros();
            int w=v->width,h=v->height;
            if(w>2560||h>1440)return 7;
            scale=sws_getCachedContext(scale,w,h,v->format,w,h,AV_PIX_FMT_BGRA,SWS_FAST_BILINEAR,NULL,NULL,NULL);
            if(!back)back=av_malloc(2560*1440*4+64);
            if(!scale||!back)return 8;
            uint8_t *planes[4]={back};
            int stride[4]={w*4};
            if(sws_scale(scale,(const uint8_t *const *)v->data,v->linesize,0,h,planes,stride)!=h)return 9;
            AcquireSRWLockExclusive(&lock);
            uint8_t *old=front;front=back;back=old;width=w;height=h;
            ReleaseSRWLockExclusive(&lock);
            sample(micros()-start);
            if(!InterlockedExchange(&pending,1))PostMessageW(win,WM_APP+1,0,0);
            else InterlockedIncrement(&skipped);
            if(eyeOpen())eyeLook(v,micros());
        }
    }
    return received?0:10;
}
/* Window look: the panel's dark background, a dark title bar and a short
   note until the first frame arrives. */
static int waitDone;
/* accent colour of the panel, handed over by the bridge as VT_ACCENT=rrggbb */
static COLORREF accent(void){
    static COLORREF c=RGB(154,244,192);static int read;
    if(!read){
        char v[16];read=1;
        if(GetEnvironmentVariableA("VT_ACCENT",v,sizeof v)==6){
            unsigned x=(unsigned)strtoul(v,NULL,16);
            c=RGB((x>>16)&255,(x>>8)&255,x&255);
        }
    }
    return c;
}
/* A crash leaves a minidump for the problem report of the panel. */
static LONG WINAPI crashDump(EXCEPTION_POINTERS *e){
    typedef struct{DWORD ThreadId;EXCEPTION_POINTERS *ExceptionPointers;BOOL ClientPointers;}DumpInfo;
    typedef BOOL (WINAPI *WriteDump)(HANDLE,DWORD,HANDLE,int,DumpInfo*,void*,void*);
    HMODULE dbg=LoadLibraryW(L"dbghelp.dll");
    WriteDump write=dbg?(WriteDump)(void*)GetProcAddress(dbg,"MiniDumpWriteDump"):NULL;
    wchar_t dir[MAX_PATH],path[MAX_PATH+64];
    DWORD n=GetEnvironmentVariableW(L"LOCALAPPDATA",dir,MAX_PATH);
    if(write&&n&&n<MAX_PATH){
        SYSTEMTIME t;GetLocalTime(&t);
        swprintf(path,MAX_PATH+64,L"%ls\\VeyraTogether",dir);
        CreateDirectoryW(path,NULL);
        swprintf(path,MAX_PATH+64,L"%ls\\VeyraTogether\\crash-%04d%02d%02d-%02d%02d%02d-vtplay.dmp",dir,t.wYear,t.wMonth,t.wDay,t.wHour,t.wMinute,t.wSecond);
        HANDLE f=CreateFileW(path,GENERIC_WRITE,0,NULL,CREATE_ALWAYS,FILE_ATTRIBUTE_NORMAL,NULL);
        if(f!=INVALID_HANDLE_VALUE){
            DumpInfo info={GetCurrentThreadId(),e,FALSE};
            write(GetCurrentProcess(),GetCurrentProcessId(),f,0 /* MiniDumpNormal */,&info,NULL,NULL);
            CloseHandle(f);
        }
    }
    fprintf(stderr,"VTPlay crashed: exception 0x%08lx\n",e&&e->ExceptionRecord?e->ExceptionRecord->ExceptionCode:0);
    return EXCEPTION_EXECUTE_HANDLER;
}
static HBRUSH backBrush(void){
    static HBRUSH b;
    if(!b)b=CreateSolidBrush(RGB(14,15,18));
    return b;
}
static void waiting(HDC dc,const RECT *r){
    FillRect(dc,r,backBrush());
    int h=r->bottom-r->top,cx=(r->left+r->right)/2,cy=(r->top+r->bottom)/2;
    int size=h/22<18?18:h/22;
    HFONT big=CreateFontW(-size,0,0,0,FW_SEMIBOLD,0,0,0,DEFAULT_CHARSET,0,0,CLEARTYPE_QUALITY,0,L"Segoe UI");
    HFONT small=CreateFontW(-(size*2/3),0,0,0,FW_NORMAL,0,0,0,DEFAULT_CHARSET,0,0,CLEARTYPE_QUALITY,0,L"Segoe UI");
    /* a small screen glyph in the accent colour */
    HPEN pen=CreatePen(PS_SOLID,size/6<2?2:size/6,accent());
    HGDIOBJ oldPen=SelectObject(dc,pen),oldBrush=SelectObject(dc,GetStockObject(NULL_BRUSH));
    int gw=size*3,gh=size*2,gy=cy-size*3;
    RoundRect(dc,cx-gw/2,gy-gh/2,cx+gw/2,gy+gh/2,size/2,size/2);
    MoveToEx(dc,cx,gy+gh/2,NULL);LineTo(dc,cx,gy+gh/2+size/2);
    MoveToEx(dc,cx-size/2,gy+gh/2+size/2,NULL);LineTo(dc,cx+size/2,gy+gh/2+size/2);
    POINT tri[3]={{cx-size/4,gy-size/3},{cx-size/4,gy+size/3},{cx+size/3,gy}};
    HBRUSH fill=CreateSolidBrush(accent());
    SelectObject(dc,fill);Polygon(dc,tri,3);
    SelectObject(dc,oldPen);SelectObject(dc,oldBrush);DeleteObject(pen);DeleteObject(fill);
    SetBkMode(dc,TRANSPARENT);
    RECT t={r->left,cy-size/2,r->right,cy+size};
    HGDIOBJ oldFont=SelectObject(dc,big);SetTextColor(dc,RGB(238,239,242));
    DrawTextW(dc,L"Ожидание видео",-1,&t,DT_CENTER|DT_TOP|DT_SINGLELINE|DT_NOPREFIX);
    t.top=cy+size;t.bottom=cy+size*3;
    SelectObject(dc,small);SetTextColor(dc,RGB(150,154,163));
    DrawTextW(dc,L"Окно покажет игру, как только придёт первый кадр",-1,&t,DT_CENTER|DT_TOP|DT_SINGLELINE|DT_NOPREFIX);
    SelectObject(dc,oldFont);DeleteObject(big);DeleteObject(small);
}
static void darkTitle(HWND w){
    HMODULE dwm=LoadLibraryW(L"dwmapi.dll");
    if(!dwm)return;
    typedef HRESULT (WINAPI *setAttr)(HWND,DWORD,LPCVOID,DWORD);
    setAttr set=(setAttr)(void*)GetProcAddress(dwm,"DwmSetWindowAttribute");
    BOOL on=TRUE;
    /* 20 on Windows 10 20H1 and newer, 19 on older builds */
    if(set&&FAILED(set(w,20,&on,sizeof(on))))set(w,19,&on,sizeof(on));
    if(set){COLORREF caption=RGB(14,15,18);set(w,35,&caption,sizeof(caption));} /* Windows 11 caption colour */
}
/* 10.4: inside the Veyra window ("parent=<HWND>"): Veyra places and sizes
   this child window, keeps the keyboard focus and owns full screen. */
static HWND parentWin;
static LRESULT CALLBACK windowProc(HWND w,UINT m,WPARAM key,LPARAM lp){
    static RECT prev;
    static int full;
    switch(m){
    case WM_MOUSEMOVE:
    case WM_LBUTTONDOWN:
    case WM_RBUTTONDOWN:
        SetCursor(LoadCursor(NULL, IDC_ARROW));
        SetTimer(w, 12, 1850, NULL);
        return 0;
    case WM_TIMER:
        if(key==12){
            POINT pt;
            KillTimer(w,12);
            if(GetCursorPos(&pt) && WindowFromPoint(pt)==w)SetCursor(NULL);
            return 0;
        }
        break;
    case WM_MOUSEACTIVATE:
        if(parentWin)return MA_NOACTIVATE;
        break;
    case WM_KEYDOWN:
        if(parentWin)break;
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
    case WM_SIZE:
        InterlockedExchange(&resized,1);
        break;
    case WM_ERASEBKGND:
        if(gpu&&!gpuDead&&received)return 1;
        {RECT r;GetClientRect(w,&r);FillRect((HDC)key,&r,backBrush());}
        return 1;
    case WM_APP+1: InvalidateRect(w,NULL,FALSE);return 0;
    case WM_APP+2:{
        if(parentWin){
            if(received&&!waitDone){waitDone=1;InvalidateRect(w,NULL,TRUE);}
            return 0;
        }
        wchar_t t[160];LONG fps=titleFps,p=titleP50x10;
        if(received)
            swprintf(t,160,L"Veyra Together · %ls   ·   %ld к/с   ·   задержка %ld.%ld мс   |   F — весь экран   Q — выход",
                gpu&&!gpuDead?L"GPU":L"CPU",fps,p/10,p%10);
        else swprintf(t,160,L"Veyra Together · ожидание видео   |   F — весь экран   Q — выход");
        SetWindowTextW(w,t);
        if(received&&!waitDone){waitDone=1;InvalidateRect(w,NULL,TRUE);}
        return 0;
    }
    case WM_PAINT:{
        PAINTSTRUCT ps;HDC dc=BeginPaint(w,&ps);
        RECT r;GetClientRect(w,&r);
        if(!received){waiting(dc,&r);EndPaint(w,&ps);return 0;}
        if(gpu&&!gpuDead){EndPaint(w,&ps);return 0;}
        AcquireSRWLockShared(&lock);
        if(front&&r.right&&r.bottom){
            int x=r.right,y=r.bottom;
            if(x*height>y*width)x=y*width/height;else y=x*height/width;
            BITMAPINFO b={0};b.bmiHeader.biSize=sizeof(BITMAPINFOHEADER);
            b.bmiHeader.biWidth=width;b.bmiHeader.biHeight=-height;b.bmiHeader.biPlanes=1;b.bmiHeader.biBitCount=32;
            int left=(r.right-x)/2,top=(r.bottom-y)/2;
            if(StretchDIBits(dc,left,top,x,y,0,0,width,height,front,&b,DIB_RGB_COLORS,SRCCOPY)>0){painted++;shownNow();}
            ExcludeClipRect(dc,left,top,left+x,top+y);
        }
        InterlockedExchange(&pending,0);
        ReleaseSRWLockShared(&lock);
        FillRect(dc,&r,backBrush());
        EndPaint(w,&ps);return 0;
    }
    case WM_DESTROY:PostQuitMessage(0);return 0;
    }
    return DefWindowProcW(w,m,key,lp);
}
/* The decoder and the presenter share one D3D11 device, so decoded textures
   are presented without leaving the GPU. */
static int startGPU(void){
    if(av_hwdevice_ctx_create(&device,AV_HWDEVICE_TYPE_D3D11VA,NULL,NULL,0)<0)return 0;
    dx=((AVHWDeviceContext*)device->data)->hwctx;
    if(!dx->video_device||!dx->video_context){av_buffer_unref(&device);dx=NULL;return 0;}
    fresh=CreateEventW(NULL,FALSE,FALSE,NULL);
    quit=CreateEventW(NULL,TRUE,FALSE,NULL);
    if(!fresh||!quit||!CreateThread(NULL,0,render,NULL,0,NULL)){av_buffer_unref(&device);dx=NULL;return 0;}
    return 1;
}
/* Only advertise AV1 with a D3D11 Main profile that accepts NV12. */
static int av1Probe(void){
    static const GUID main0={0xb8be4ccb,0xcf53,0x46ba,{0x8d,0x59,0xd6,0xb8,0xa6,0xda,0x5d,0x2a}};
    if(!av_find_input_format("obu")||!avcodec_find_decoder_by_name("av1"))return 1;
    AVBufferRef *dev=NULL;
    if(av_hwdevice_ctx_create(&dev,AV_HWDEVICE_TYPE_D3D11VA,NULL,NULL,0)<0)return 1;
    AVD3D11VADeviceContext *d=((AVHWDeviceContext*)dev->data)->hwctx;
    BOOL ok=FALSE;
    if(d->video_device && FAILED(ID3D11VideoDevice_CheckVideoDecoderFormat(d->video_device,&main0,DXGI_FORMAT_NV12,&ok)))ok=FALSE;
    av_buffer_unref(&dev);
    return ok?0:1;
}
int main(int argc,char **argv){
    if(argc==2&&!strcmp(argv[1],"probe-av1"))return av1Probe();
    if(argc>2&&!strcmp(argv[2],"av1"))container="obu";
    const char *mode=argc>1?argv[1]:"cpu";
    if(argc>2&&!strcmp(argv[2],"h264"))container="h264";
    if(argc>2&&!strcmp(argv[2],"hevc"))container="hevc"; /* 11.9: raw H.265 from Native RTP */
    verify=!strcmp(mode,"check")||!strcmp(mode,"checkgpu");
    gpu=!strcmp(mode,"gpu")||!strcmp(mode,"checkgpu");
    hw=gpu||!strcmp(mode,"gdi");
    SetUnhandledExceptionFilter(crashDump);
    SetProcessDPIAware();
    WNDCLASSW wc={0};wc.lpfnWndProc=windowProc;wc.hInstance=GetModuleHandleW(NULL);
    wc.hCursor=LoadCursor(NULL,IDC_ARROW);wc.lpszClassName=L"TogetherVideo8";
    wc.hbrBackground=backBrush();
    wc.hIcon=LoadIconW(GetModuleHandleW(NULL),MAKEINTRESOURCEW(1));
    if(!wc.hIcon)wc.hIcon=LoadIcon(NULL,IDI_APPLICATION);
    if(!RegisterClassW(&wc))return 11;
    for(int i=3;i<argc;i++)
        if(!strncmp(argv[i],"parent=",7))parentWin=(HWND)(uintptr_t)_strtoui64(argv[i]+7,NULL,10);
        else if(!strcmp(argv[i],"pace"))pace=1;
        else if(!strncmp(argv[i],"eye=",4))eye=OpenEventA(SYNCHRONIZE,FALSE,argv[i]+4);
    if(parentWin&&!IsWindow(parentWin))parentWin=NULL;
    if(parentWin){
        /* hidden until Veyra gives it a place */
        win=CreateWindowExW(WS_EX_NOACTIVATE,wc.lpszClassName,L"Veyra Together",
            WS_CHILD|WS_CLIPSIBLINGS,0,0,16,16,parentWin,NULL,wc.hInstance,NULL);
    }
    if(!win){
        parentWin=NULL;
        win=CreateWindowW(wc.lpszClassName,L"Veyra Together · ожидание видео   |   F — весь экран   Q — выход",
            WS_OVERLAPPEDWINDOW,CW_USEDEFAULT,CW_USEDEFAULT,1280,760,NULL,NULL,wc.hInstance,NULL);
        if(!win)return 12;
        darkTitle(win);
        ShowWindow(win,SW_SHOW);
    }
    if(gpu&&!startGPU()){
        fprintf(stderr,"GPU presentation unavailable, using CPU copy\n");
        InterlockedExchange(&gpuDead,1);InterlockedIncrement(&fallbacks);
    }
    HANDLE t=CreateThread(NULL,0,decode,NULL,0,NULL);
    if(!t)return 13;
    for(;;){
        DWORD res=MsgWaitForMultipleObjects(1,&t,FALSE,INFINITE,QS_ALLINPUT);
        if(res==WAIT_OBJECT_0){
            DWORD code=1;GetExitCodeThread(t,&code);
            InvalidateRect(win,NULL,FALSE);UpdateWindow(win);
            if(gpu&&!gpuDead)Sleep(200); /* let the presenter show the last frame */
            if(quit)SetEvent(quit);
            report("final");
            if(verify)fprintf(stderr,"decoded=%ld painted=%ld presented=%ld superseded=%ld\n",received,painted,presented,skipped);
            const LONG shown=gpu&&!gpuDead?presented:painted;
            return verify&&(!shown||received<10||(!strcmp(mode,"checkgpu")&&gpuDead))?14:(int)code;
        }
        if(res==WAIT_FAILED)return 15;
        MSG msg;
        while(PeekMessageW(&msg,NULL,0,0,PM_REMOVE)){
            if(msg.message==WM_QUIT)return 0;
            TranslateMessage(&msg);DispatchMessageW(&msg);
        }
    }
}
