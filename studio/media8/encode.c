// SPDX-License-Identifier: GPL-3.0-only
// One AVPacket per pipe record. Control bytes are target Mbps; 0 requests IDR.
// Sources: "test" (testsrc2 + libx264), a window handle (gfxcapture, WGC), or
// "vcam:<pid>" — the Veyra engine frame published by its virtual camera
// (NV12, after the engine's own processing, without panels or window chrome).
// In vcam mode the second header field is the time from the producer
// finishing the frame to the packet being ready, in microseconds.
#include <windows.h>
#include <stdio.h>
#include <stdint.h>
#include <stdlib.h>
#include <string.h>
#include <fcntl.h>
#include <io.h>
#include <libavfilter/avfilter.h>
#include <libavfilter/buffersink.h>
#include <libavfilter/buffersrc.h>
#include <libavutil/hwcontext.h>
#include <libavutil/hwcontext_d3d11va.h>
#include <libavutil/opt.h>
#include <libavcodec/avcodec.h>

#define CHECK(f) do {int ret8=(f);if(ret8<0){fprintf(stderr,"%s: %s\n",#f,av_err2str(ret8));return 1;}}while(0)
/* 11.1: a keyframe the guest asks for (PLI, control byte 0) must be an IDR:
   the guest waits for NAL type 5 after a loss, and h264_nvenc turns a forced
   I picture into a plain intra frame unless forced-idr is set. With requested
   keyframes working, the planned ones come every 4 s instead of every second:
   at a constant bitrate each planned keyframe is a visibly softer picture and
   a burst on the network. */
static void lowDelay(AVCodecContext *c,int fps){
    c->max_b_frames=0;c->gop_size=fps*4;c->flags|=AV_CODEC_FLAG_LOW_DELAY;
    av_opt_set_int(c->priv_data,"forced-idr",1,0);
}
static void rate(AVCodecContext *c,int mb){
    c->bit_rate=c->rc_max_rate=mb*1000000;
    c->rc_buffer_size=mb*34000;
}
static int input(AVCodecContext *c,int limit){
    HANDLE in=GetStdHandle(STD_INPUT_HANDLE);
    DWORD available=0,n;
    int key=0;
    uint8_t buf[64];
    if(PeekNamedPipe(in,NULL,0,NULL,&available,NULL)&&available &&
       ReadFile(in,buf,available>64?64:available,&n,NULL)){
        for(DWORD i=0;i<n;i++){
            if(!buf[i]) key=1;
            if(buf[i]>=3&&buf[i]<=limit)rate(c,buf[i]);
        }
    }
    return key;
}
static int64_t micros(void){
    LARGE_INTEGER ticks,hz;
    QueryPerformanceCounter(&ticks);QueryPerformanceFrequency(&hz);
    return (int64_t)(ticks.QuadPart*(1000000.0/hz.QuadPart));
}
/* The producer's clock: QueryPerformanceCounter in 100 ns units. */
static uint64_t now100(void){
    LARGE_INTEGER c,f;QueryPerformanceCounter(&c);QueryPerformanceFrequency(&f);
    const uint64_t a=(uint64_t)c.QuadPart,u=(uint64_t)f.QuadPart;
    return a/u*10000000ull+a%u*10000000ull/u;
}

/* ---- Veyra virtual camera queue (protocol 2), read only ----
   Header (216 bytes): state@8, offsets[6]@12, cx@40, cy@44, interval@48,
   magic@56, version@60, owner@64, alive_tick@68, dirty@72, sequence@80.
   Each slot: timestamp, sequence, written (u64) + 8 reserved, then NV12 with
   pitch = width. */
typedef struct {
    HANDLE map,lock;
    const uint8_t *base;
    uint32_t w,h,size,stride;
    DWORD owner;
    uint64_t seq;
} Cam;
static uint32_t u32(const uint8_t *p){uint32_t x;memcpy(&x,p,4);return x;}
static uint64_t u64(const uint8_t *p){uint64_t x;memcpy(&x,p,8);return x;}
static int camAlive(const Cam *s,const uint8_t *p){
    return u32(p+56)==0x56595241u&&u32(p+60)==2&&u32(p+64)==s->owner&&u32(p+8)==2&&
        GetTickCount()-u32(p+68)<=2000;
}
static void camClose(Cam *s){
    if(s->base)UnmapViewOfFile(s->base);
    if(s->map)CloseHandle(s->map);
    if(s->lock)CloseHandle(s->lock);
    DWORD owner=s->owner;memset(s,0,sizeof(*s));s->owner=owner;
}
static int camOpen(Cam *s){
    s->map=OpenFileMappingW(FILE_MAP_READ,FALSE,L"Local\\VeyraVirtualCameraVideoV2");
    s->lock=OpenMutexW(SYNCHRONIZE|MUTEX_MODIFY_STATE,FALSE,L"Local\\VeyraVirtualCameraFrameMutexV2");
    if(!s->map||!s->lock)goto bad;
    s->base=MapViewOfFile(s->map,FILE_MAP_READ,0,0,216);
    if(!s->base||!camAlive(s,s->base))goto bad;
    s->w=u32(s->base+40);s->h=u32(s->base+44);
    if(s->w<2||s->h<2||s->w>8192||s->h>8192||((s->w|s->h)&1)||(uint64_t)s->w*s->h>33554432u)goto bad;
    s->size=s->w*s->h*3/2;s->stride=(s->size+63)&~31u;
    UnmapViewOfFile(s->base);
    s->base=MapViewOfFile(s->map,FILE_MAP_READ,0,0,224+6*(SIZE_T)s->stride);
    if(s->base)return 1;
bad:
    camClose(s);return 0;
}
/* 1: a newer frame was copied into f; 0: nothing new yet; -1: the queue is gone or changed. */
static int camRead(Cam *s,AVFrame *f,uint64_t *ts,uint64_t *written){
    DWORD r=WaitForSingleObject(s->lock,4);
    if(r==WAIT_TIMEOUT)return 0;
    if(r!=WAIT_OBJECT_0){if(r==WAIT_ABANDONED)ReleaseMutex(s->lock);return -1;}
    const uint8_t *p=s->base;
    int ok=-1;
    if(camAlive(s,p)&&u32(p+40)==s->w&&u32(p+44)==s->h){
        const uint64_t n=u64(p+80);const unsigned i=(unsigned)(n%6);
        const unsigned off=224+i*s->stride;
        if(u32(p+72)||!n||n==s->seq)ok=0;
        else if(u32(p+12+4*i)==off&&u64(p+off+8)==n){
            const uint8_t *src=p+off+32;
            for(uint32_t y=0;y<s->h;y++)memcpy(f->data[0]+(size_t)y*f->linesize[0],src+(size_t)y*s->w,s->w);
            src+=(size_t)s->w*s->h;
            for(uint32_t y=0;y<s->h/2;y++)memcpy(f->data[1]+(size_t)y*f->linesize[1],src+(size_t)y*s->w,s->w);
            *ts=u64(p+off);*written=u64(p+off+16);s->seq=n;ok=1;
        }else ok=0;
    }
    ReleaseMutex(s->lock);return ok;
}
/* Fit the engine frame into the requested 16:9 box, never upscaling. */
static void fit(uint32_t w,uint32_t h,int box,int *tw,int *th){
    const int bw=box*16/9,bh=box;
    if((int)w<=bw&&(int)h<=bh){*tw=(int)w;*th=(int)h;return;}
    double s=(double)bw/w;if((double)bh/h<s)s=(double)bh/h;
    *tw=((int)(w*s))&~1;*th=((int)(h*s))&~1;
    if(*tw<2)*tw=2;if(*th<2)*th=2;
}
/* buffersrc(nv12) -> [hwupload -> scale_d3d11] on the NVIDIA device, or the
   same on the CPU when D3D11 filters are unavailable. */
static AVFilterGraph *camGraph(AVBufferRef *dev,const Cam *s,int tw,int th,int fps,AVFilterContext **src,AVFilterContext **sink){
    AVFilterGraph *g=avfilter_graph_alloc();
    if(!g)return NULL;
    g->nb_threads=1;
    char args[256];
    snprintf(args,sizeof(args),"video_size=%ux%u:pix_fmt=nv12:time_base=1/%d:frame_rate=%d/1:pixel_aspect=1/1",s->w,s->h,fps,fps);
    if(avfilter_graph_create_filter(src,avfilter_get_by_name("buffer"),"camera",args,NULL,g)<0)goto bad;
    AVFilterContext *last=*src;
    const int scaled=tw!=(int)s->w||th!=(int)s->h;
    if(dev){
        /* the video processor of scale_d3d11 reads textures made as render targets */
        AVD3D11VADeviceContext *dx=((AVHWDeviceContext*)dev->data)->hwctx;
        dx->BindFlags=scaled?D3D11_BIND_RENDER_TARGET:0;
        AVFilterContext *up=avfilter_graph_alloc_filter(g,avfilter_get_by_name("hwupload"),"upload");
        if(!up)goto bad;
        up->hw_device_ctx=av_buffer_ref(dev);
        if(avfilter_init_str(up,NULL)<0||avfilter_link(last,0,up,0)<0)goto bad;
        last=up;
        if(scaled){
            AVFilterContext *sc=avfilter_graph_alloc_filter(g,avfilter_get_by_name("scale_d3d11"),"scale");
            if(!sc)goto bad;
            sc->hw_device_ctx=av_buffer_ref(dev);
            /* 14.1: without a format scale_d3d11 refuses to start, and every
               720p picture was made by the processor */
            snprintf(args,sizeof(args),"width=%d:height=%d:format=nv12",tw,th);
            if(avfilter_init_str(sc,args)<0||avfilter_link(last,0,sc,0)<0)goto bad;
            last=sc;
        }
    }else if(scaled){
        AVFilterContext *sc=NULL;
        snprintf(args,sizeof(args),"w=%d:h=%d:flags=bilinear",tw,th);
        if(avfilter_graph_create_filter(&sc,avfilter_get_by_name("scale"),"scale",args,NULL,g)<0||avfilter_link(last,0,sc,0)<0)goto bad;
        last=sc;
    }
    if(avfilter_graph_create_filter(sink,avfilter_get_by_name("buffersink"),"frames",NULL,NULL,g)<0||avfilter_link(last,0,*sink,0)<0)goto bad;
    if(avfilter_graph_config(g,NULL)<0)goto bad;
    return g;
bad:
    avfilter_graph_free(&g);return NULL;
}

/* codec kinds: 0 H.264, 1 AV1, 2 H.265 (11.9) */
enum{K264=0,KAV1=1,KHEVC=2};
static const char *encoderName(int test,int kind){
    if(test)return kind==KHEVC?"libx265":"libx264";
    return kind==KAV1?"av1_nvenc":kind==KHEVC?"hevc_nvenc":"h264_nvenc";
}
static int openEncoder(AVCodecContext **cp,const AVCodec *codec,AVFrame *f,int test,int kind){
    for(int safe=0;;safe=1){
        AVCodecContext *c=*cp;
        c->width=f->width;c->height=f->height;c->pix_fmt=f->format;
        if(f->hw_frames_ctx){
            if(f->format!=AV_PIX_FMT_D3D11)return 7;
            c->hw_frames_ctx=av_buffer_ref(f->hw_frames_ctx);
            if(!c->hw_frames_ctx)return 8;
        }
        AVDictionary *opts=NULL;
        av_dict_set(&opts,"preset",test?"ultrafast":"p4",0);
        av_dict_set(&opts,"tune",test?"zerolatency":"ull",0);
        if(test&&kind==KHEVC)av_dict_set(&opts,"x265-params","log-level=error:scenecut=0",0);
        if(!test){
            av_dict_set(&opts,"rc","cbr",0);
            av_dict_set(&opts,"spatial-aq","1",0);
            av_dict_set(&opts,"aq-strength","7",0);
            av_dict_set(&opts,"zerolatency","1",0);
            av_dict_set(&opts,"delay","0",0);
            av_dict_set(&opts,"rc-lookahead","0",0);
            /* 11.3: High rather than Baseline: CABAC and the 8x8 transform
               give the same picture for ~15% fewer bits, and flat areas (sky,
               menus) no longer show the 16x16 grid at 10-15 Mbit/s. Every
               guest decodes with FFmpeg (VTPlay), so the profile is free to
               choose. A quarter-resolution first pass spreads the bits of a
               frame better under the tight VBV for well under a millisecond.
               A driver that refuses either gets the 11.2 settings. */
            /* 11.9: H.265 Main: no 16x16 grid at all (blocks up to 32x32, a
               stronger deblocking filter and SAO) and ~30% fewer bits for
               the same picture; the fallback only drops the first pass. */
            if(kind==K264)av_dict_set(&opts,"profile",safe?"baseline":"high",0);
            if(kind==KHEVC)av_dict_set(&opts,"profile","main",0);
            if(!safe)av_dict_set(&opts,"multipass","qres",0);
        }
        const int ret=avcodec_open2(c,codec,&opts);
        if(ret>=0){
            if(av_dict_count(opts)>0){fprintf(stderr,"unused: %s\n",av_dict_iterate(opts,NULL)->key);return 9;}
            av_dict_free(&opts);
            if(!test)fprintf(stderr,"encoder %dx%d %s\n",c->width,c->height,kind==KHEVC?(safe?"main":"main qres"):safe?"baseline":"high qres");
            return 0;
        }
        av_dict_free(&opts);
        fprintf(stderr,"avcodec_open2: %s\n",av_err2str(ret));
        if(safe||test)return 1;
        AVCodecContext *n=avcodec_alloc_context3(codec);
        if(!n)return 6;
        n->time_base=c->time_base;n->framerate=c->framerate;
        lowDelay(n,c->framerate.num);
        n->bit_rate=c->bit_rate;n->rc_max_rate=c->rc_max_rate;n->rc_buffer_size=c->rc_buffer_size;
        avcodec_free_context(cp);*cp=n;
    }
}
/* Send one frame and write every packet; age is subtracted from the measured
   time when the caller knows when the frame came into existence. */
static int encodeOne(AVCodecContext *c,AVFrame *f,AVPacket *pkt,int64_t start){
    CHECK(avcodec_send_frame(c,f));
    av_frame_unref(f);
    int ret;
    while((ret=avcodec_receive_packet(c,pkt))>=0){
        uint32_t header[3]={(uint32_t)pkt->size,(uint32_t)(micros()-start),(uint32_t)(c->bit_rate/1000000)};
        if(fwrite(header,sizeof(header),1,stdout)!=1||fwrite(pkt->data,1,pkt->size,stdout)!=(size_t)pkt->size||fflush(stdout))return 10;
        av_packet_unref(pkt);
    }
    return ret==AVERROR(EAGAIN)?0:11;
}

static int camera(DWORD owner,int h,int fps,int mb,int kind){
    Cam cam={0};cam.owner=owner;
    const DWORD begin=GetTickCount();
    while(!camOpen(&cam)){
        if(GetTickCount()-begin>3000){fprintf(stderr,"virtual camera: no frames\n");return 20;}
        Sleep(20);
    }
    int tw,th;fit(cam.w,cam.h,h,&tw,&th);
    AVBufferRef *dev=NULL;
    AVDictionary *opts=NULL;
    av_dict_set(&opts,"vendor_id","0x10de",0);
    if(av_hwdevice_ctx_create(&dev,AV_HWDEVICE_TYPE_D3D11VA,NULL,opts,0)<0)dev=NULL;
    av_dict_free(&opts);
    AVFilterContext *src=NULL,*sink=NULL;
    AVFilterGraph *g=dev?camGraph(dev,&cam,tw,th,fps,&src,&sink):NULL;
    const char *path="d3d11";
    if(!g){path="cpu";g=camGraph(NULL,&cam,tw,th,fps,&src,&sink);}
    if(!g){camClose(&cam);return 21;}
    fprintf(stderr,"virtual camera %ux%u -> %dx%d via %s\n",cam.w,cam.h,tw,th,path);
    const AVCodec *codec=avcodec_find_encoder_by_name(encoderName(0,kind));
    AVCodecContext *c=NULL;
    AVFrame *in=NULL,*out=av_frame_alloc();
    AVPacket *pkt=av_packet_alloc();
    if(!codec||!out||!pkt)return 6;
#define NEW_CONTEXT() do{avcodec_free_context(&c);c=avcodec_alloc_context3(codec);if(!c)return 6; \
    c->time_base=(AVRational){1,fps};c->framerate=(AVRational){fps,1}; \
    lowDelay(c,fps);rate(c,mb);}while(0)
    NEW_CONTEXT();
    const uint64_t interval=10000000ull/(uint64_t)fps;
    uint64_t first=0,lastTs=0,idle=GetTickCount();
    int64_t lastPts=-1;
    int opened=0,cpu=!strcmp(path,"cpu");
    for(;;){
        if(!in){
            in=av_frame_alloc();
            if(!in)return 6;
            in->format=AV_PIX_FMT_NV12;in->width=(int)cam.w;in->height=(int)cam.h;
            if(av_frame_get_buffer(in,32)<0)return 6;
        }
        uint64_t ts=0,written=0;
        const int got=camRead(&cam,in,&ts,&written);
        if(got<0){fprintf(stderr,"virtual camera stopped\n");return 22;}
        if(!got){
            /* 14.1: another frame generation or upscaler makes Veyra build its
               picture anew, about 3 s without a frame. That used to end the
               game on both PCs. The bridge starts us again after a longer
               break (pause.go). */
            if(GetTickCount()-idle>8000){fprintf(stderr,"virtual camera: no new frames\n");return 23;}
            Sleep(1);continue;
        }
        idle=GetTickCount();
        /* Newer than the encoder's rate: keep the pace, the next copy takes the newest frame. */
        if(lastPts>=0&&ts-lastTs<interval*3/4)continue;
        if(!first)first=ts;
        int64_t pts=(int64_t)((ts-first+interval/2)/interval);
        if(pts<=lastPts)pts=lastPts+1;
        lastPts=pts;lastTs=ts;
        in->pts=pts;
        const uint64_t age=now100()-written;
        const int64_t start=micros()-(int64_t)(age<10000000ull?age/10:0);
        /* 14.1: a card that refuses to scale must not end the show: the
           processor takes over, as when the filters are missing. */
        AVFrame *spare=opened||cpu?NULL:av_frame_clone(in);
        int ret=av_buffersrc_add_frame_flags(src,in,AV_BUFFERSRC_FLAG_PUSH);
        av_frame_free(&in);
        if(ret>=0)ret=av_buffersink_get_frame(sink,out);
        if(ret<0&&ret!=AVERROR(EAGAIN)&&spare){
            fprintf(stderr,"D3D11 frames failed (%s), using CPU frames\n",av_err2str(ret));
            cpu=1;
            avfilter_graph_free(&g);
            g=camGraph(NULL,&cam,tw,th,fps,&src,&sink);
            if(!g)return 21;
            ret=av_buffersrc_add_frame_flags(src,spare,AV_BUFFERSRC_FLAG_PUSH);
            if(ret>=0)ret=av_buffersink_get_frame(sink,out);
        }
        av_frame_free(&spare);
        for(;ret>=0;ret=av_buffersink_get_frame(sink,out)){
            if(!opened){
                int e=openEncoder(&c,codec,out,0,kind);
                if(e&&out->hw_frames_ctx){
                    /* NVENC refused D3D11 input: scale on the CPU and let NVENC upload. */
                    fprintf(stderr,"NVENC D3D11 input failed (%d), using CPU frames\n",e);
                    av_frame_unref(out);
                    avfilter_graph_free(&g);
                    cpu=1;
                    g=camGraph(NULL,&cam,tw,th,fps,&src,&sink);
                    if(!g)return 21;
                    NEW_CONTEXT();
                    ret=AVERROR(EAGAIN);
                    break;
                }
                if(e)return e;
                opened=1;
            }
            out->pict_type=input(c,mb)?AV_PICTURE_TYPE_I:AV_PICTURE_TYPE_NONE;
            int e=encodeOne(c,out,pkt,start);
            if(e)return e;
        }
        if(ret<0&&ret!=AVERROR(EAGAIN))return 25;
    }
}

/* 14.1: "scale": does this card make 720p out of a 1080p camera frame? The
   same graph as a show uses, on any vendor; prints how it went. */
static int scaleCheck(void){
    Cam cam={0};cam.w=1920;cam.h=1080;
    AVBufferRef *dev=NULL;
    if(av_hwdevice_ctx_create(&dev,AV_HWDEVICE_TYPE_D3D11VA,NULL,NULL,0)<0){printf("no D3D11 video device\n");return 1;}
    AVFilterContext *src=NULL,*sink=NULL;
    AVFilterGraph *g=camGraph(dev,&cam,1280,720,60,&src,&sink);
    if(!g){printf("the scaling graph did not start\n");return 2;}
    AVFrame *in=av_frame_alloc(),*out=av_frame_alloc();
    if(!in||!out)return 6;
    in->format=AV_PIX_FMT_NV12;in->width=1920;in->height=1080;
    if(av_frame_get_buffer(in,32)<0)return 6;
    memset(in->data[0],120,(size_t)in->linesize[0]*1080);
    memset(in->data[1],128,(size_t)in->linesize[1]*540);
    in->pts=0;
    int ret=av_buffersrc_add_frame_flags(src,in,AV_BUFFERSRC_FLAG_PUSH);
    if(ret>=0)ret=av_buffersink_get_frame(sink,out);
    if(ret<0){printf("scaling failed: %s\n",av_err2str(ret));return 3;}
    printf("scaled to %dx%d on the card\n",out->width,out->height);
    return out->width==1280&&out->height==720&&out->format==AV_PIX_FMT_D3D11?0:4;
}

int main(int argc,char **argv){
    if(argc==2&&!strcmp(argv[1],"scale"))return scaleCheck();
    if(argc!=6)return 2;
    const int test=!strcmp(argv[1],"test");
    const int vcam=!strncmp(argv[1],"vcam:",5);
    int h=atoi(argv[2]),fps=atoi(argv[3]),mb=atoi(argv[4]);
    const int kind=!strcmp(argv[5],"av1")?KAV1:!strcmp(argv[5],"hevc")?KHEVC:K264;
    if((h!=1080&&h!=720&&h!=1440)||(fps!=30&&fps!=60&&fps!=120)||mb<3||mb>150)return 2;
    int w=h*16/9;
    _setmode(_fileno(stdout),_O_BINARY);
    if(!avcodec_find_encoder_by_name(encoderName(0,kind))||!avcodec_find_encoder_by_name("h264_nvenc"))return 3;
    if(vcam){
        const DWORD owner=(DWORD)strtoul(argv[1]+5,NULL,10);
        if(!owner)return 2;
        timeBeginPeriod(1);
        return camera(owner,h,fps,mb,kind);
    }
    AVFilterGraph *g=avfilter_graph_alloc();
    g->nb_threads=1;
    const AVFilter *gfx=avfilter_get_by_name("gfxcapture");
    if(!gfx)return 3;
    AVFilterContext *src=avfilter_graph_alloc_filter(g,test?avfilter_get_by_name("testsrc2"):gfx,"capture");
    AVFilterContext *sink=NULL;
    char args[256];
    if(!src)return 4;
    if(test)snprintf(args,sizeof(args),"size=%dx%d:rate=%d",w,h,fps);
    else{
        AVBufferRef *dev=NULL;
        AVDictionary *opts=NULL;
        av_dict_set(&opts,"vendor_id","0x10de",0);
        CHECK(av_hwdevice_ctx_create(&dev,AV_HWDEVICE_TYPE_D3D11VA,NULL,opts,0));
        av_dict_free(&opts);
        src->hw_device_ctx=dev;
        snprintf(args,sizeof(args),"hwnd=%llu:width=%d:height=%d:max_framerate=%d:capture_cursor=0:resize_mode=scale_aspect:output_fmt=bgra",strtoull(argv[1],NULL,10),w,h,fps);
    }
    CHECK(avfilter_init_str(src,args));
    CHECK(avfilter_graph_create_filter(&sink,avfilter_get_by_name("buffersink"),"frames",NULL,NULL,g));
    if(test){
        /* 11.9: a fixed 8-bit 4:2:0 test picture that libx264 and libx265 both take */
        AVFilterContext *fmt=NULL;
        CHECK(avfilter_graph_create_filter(&fmt,avfilter_get_by_name("format"),"yuv","pix_fmts=yuv420p",NULL,g));
        CHECK(avfilter_link(src,0,fmt,0));
        CHECK(avfilter_link(fmt,0,sink,0));
    }else CHECK(avfilter_link(src,0,sink,0));
    CHECK(avfilter_graph_config(g,NULL));
    const AVCodec *codec=avcodec_find_encoder_by_name(encoderName(test,kind));
    if(!codec)return 5;
    AVCodecContext *c=avcodec_alloc_context3(codec);
    AVFrame *f=av_frame_alloc();
    AVPacket *pkt=av_packet_alloc();
    if(!c||!f||!pkt)return 6;
    c->time_base=(AVRational){1,fps};c->framerate=(AVRational){fps,1};
    lowDelay(c,fps);
    rate(c,mb);
    for(int64_t i=0;!test||i<24;i++){
        int ret=av_buffersink_get_frame(sink,f);
        if(ret==AVERROR(EAGAIN)){Sleep(1);i--;continue;}
        CHECK(ret);
        if(!i){
            if(!test&&(!f->hw_frames_ctx||f->format!=AV_PIX_FMT_D3D11))return 7;
            int e=openEncoder(&c,codec,f,test,kind);
            if(e)return e;
        }
        f->pts=i;f->pict_type=((!test||i>=12)&&input(c,mb))?AV_PICTURE_TYPE_I:AV_PICTURE_TYPE_NONE;
        int e=encodeOne(c,f,pkt,micros());
        if(e)return e;
    }
    av_packet_free(&pkt);av_frame_free(&f);avcodec_free_context(&c);avfilter_graph_free(&g);
    return 0;
}
