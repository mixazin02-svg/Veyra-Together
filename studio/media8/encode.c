// SPDX-License-Identifier: GPL-3.0-only
// One AVPacket per pipe record. Control bytes are target Mbps; 0 requests IDR.
#include <windows.h>
#include <stdio.h>
#include <stdint.h>
#include <stdlib.h>
#include <fcntl.h>
#include <io.h>
#include <libavfilter/avfilter.h>
#include <libavfilter/buffersink.h>
#include <libavutil/hwcontext.h>
#include <libavutil/opt.h>
#include <libavcodec/avcodec.h>

#define CHECK(f) do {int ret8=(f);if(ret8<0){fprintf(stderr,"%s: %s\n",#f,av_err2str(ret8));return 1;}}while(0)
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
int main(int argc,char **argv){
    if(argc!=6)return 2;
    const int test=!strcmp(argv[1],"test");
    int h=atoi(argv[2]),fps=atoi(argv[3]),mb=atoi(argv[4]);
    int av1=!strcmp(argv[5],"av1");
    if((h!=1080&&h!=720)||(fps!=60&&fps!=120)||mb<3||mb>150)return 2;
    int w=h*16/9;
    _setmode(_fileno(stdout),_O_BINARY);
    AVFilterGraph *g=avfilter_graph_alloc();
    g->nb_threads=1;
    const AVFilter *gfx=avfilter_get_by_name("gfxcapture");
    if(!gfx||!avcodec_find_encoder_by_name("av1_nvenc")||!avcodec_find_encoder_by_name("h264_nvenc"))return 3;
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
    CHECK(avfilter_link(src,0,sink,0));
    CHECK(avfilter_graph_config(g,NULL));
    const AVCodec *codec=avcodec_find_encoder_by_name(test?"libx264":av1?"av1_nvenc":"h264_nvenc");
    if(!codec)return 5;
    AVCodecContext *c=avcodec_alloc_context3(codec);
    AVFrame *f=av_frame_alloc();
    AVPacket *pkt=av_packet_alloc();
    if(!c||!f||!pkt)return 6;
    c->time_base=(AVRational){1,fps};c->framerate=(AVRational){fps,1};
    c->max_b_frames=0;c->gop_size=fps;c->flags|=AV_CODEC_FLAG_LOW_DELAY;
    rate(c,mb);
    for(int64_t i=0;!test||i<24;i++){
        int ret=av_buffersink_get_frame(sink,f);
        if(ret==AVERROR(EAGAIN)){Sleep(1);i--;continue;}
        CHECK(ret);
        if(!i){
            c->width=f->width;c->height=f->height;c->pix_fmt=f->format;
            if(!test){
                if(!f->hw_frames_ctx||f->format!=AV_PIX_FMT_D3D11)return 7;
                c->hw_frames_ctx=av_buffer_ref(f->hw_frames_ctx);
                if(!c->hw_frames_ctx)return 8;
            }
            AVDictionary *opts=NULL;
            av_dict_set(&opts,"preset",test?"ultrafast":"p4",0);
            av_dict_set(&opts,"tune",test?"zerolatency":"ull",0);
            if(!test){
                av_dict_set(&opts,"rc","cbr",0);
                av_dict_set(&opts,"spatial-aq","1",0);
                av_dict_set(&opts,"aq-strength","7",0);
                av_dict_set(&opts,"zerolatency","1",0);
                av_dict_set(&opts,"delay","0",0);
                av_dict_set(&opts,"rc-lookahead","0",0);
                if(!av1)av_dict_set(&opts,"profile","baseline",0);
            }
            CHECK(avcodec_open2(c,codec,&opts));
            if(av_dict_count(opts)>0){fprintf(stderr,"unused: %s\n",av_dict_iterate(opts,NULL)->key);return 9;}
            av_dict_free(&opts);
        }
        f->pts=i;f->pict_type=input(c,mb)?AV_PICTURE_TYPE_I:AV_PICTURE_TYPE_NONE;
        if(test&&i==12)rate(c,8);
        int64_t start=micros();
        CHECK(avcodec_send_frame(c,f));
        av_frame_unref(f);
        while((ret=avcodec_receive_packet(c,pkt))>=0){
            uint32_t header[3]={(uint32_t)pkt->size,(uint32_t)(micros()-start),(uint32_t)(c->bit_rate/1000000)};
            if(fwrite(header,sizeof(header),1,stdout)!=1||fwrite(pkt->data,1,pkt->size,stdout)!=(size_t)pkt->size||fflush(stdout))return 10;
            av_packet_unref(pkt);
        }
        if(ret!=AVERROR(EAGAIN))return 11;
    }
    av_packet_free(&pkt);av_frame_free(&f);avcodec_free_context(&c);avfilter_graph_free(&g);
    return 0;
}
