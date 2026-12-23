// SPDX-License-Identifier: GPL-3.0-only
package main

/*
#include <windows.h>
#include <stdint.h>
#include <string.h>
typedef struct {
 HANDLE map,lock;
 const uint8_t *base;
 uint32_t width,height,size,stride;
} RenderFeed;
static uint32_t u32(const uint8_t *p){uint32_t x;memcpy(&x,p,4);return x;}
static uint64_t u64(const uint8_t *p){uint64_t x;memcpy(&x,p,8);return x;}
static int validRender(const uint8_t *p){
 return u32(p+56)==0x56595241 && u32(p+60)==2 && u32(p+64)==GetCurrentProcessId()
 && u32(p+8)==2 && GetTickCount()-u32(p+68)<=2000;
}
static void closeRender(RenderFeed *s){
 if(s->base)UnmapViewOfFile(s->base);
 if(s->map)CloseHandle(s->map);
 if(s->lock)CloseHandle(s->lock);
 memset(s,0,sizeof(*s));
}
static int openRender(RenderFeed *s){
 s->map=OpenFileMappingW(FILE_MAP_READ,FALSE,L"Local\\VeyraVirtualCameraVideoV2");
 s->lock=OpenMutexW(SYNCHRONIZE|MUTEX_MODIFY_STATE,FALSE,L"Local\\VeyraVirtualCameraFrameMutexV2");
 if(!s->map||!s->lock)goto bad;
 s->base=MapViewOfFile(s->map,FILE_MAP_READ,0,0,216);
 if(!s->base||!validRender(s->base))goto bad;
 s->width=u32(s->base+40);s->height=u32(s->base+44);
 if(s->width<2||s->height<2||s->width>4096||s->height>4096||((s->width|s->height)&1))goto bad;
 s->size=s->width*s->height*3/2;s->stride=(s->size+63)&~31u;
 UnmapViewOfFile(s->base);
 s->base=MapViewOfFile(s->map,FILE_MAP_READ,0,0,224+6*s->stride);
 if(s->base)return 1;
 bad:closeRender(s);return 0;
}
static int copyRender(RenderFeed *s, uint8_t *dst, uint32_t capacity, uint64_t *seq){
 DWORD result=WaitForSingleObject(s->lock,4);
 if(result==WAIT_TIMEOUT)return 0;
 if(result!=WAIT_OBJECT_0){if(result==WAIT_ABANDONED)ReleaseMutex(s->lock);return -1;}
 const uint8_t *p=s->base;
 int ok=-1;
 if(validRender(p)&&u32(p+40)==s->width&&u32(p+44)==s->height&&capacity==s->size){
  uint64_t n=u64(p+80);unsigned i=(unsigned)(n%6);
  unsigned off=224+i*s->stride;
  if(u32(p+72)||!n||n==*seq)ok=0;
  else if(u32(p+12+4*i)==off&&u64(p+off+8)==n){
    memcpy(dst,p+off+32,s->size);*seq=n;ok=1;
  }else ok=0; // 14.1: a frame being replaced: take the next one, the show goes on
 }
 ReleaseMutex(s->lock);return ok;
}
*/
import "C"
import (
	"context"
	"errors"
	"fmt"
	"time"
	"unsafe"
)

type renderReader struct {
	feed      C.RenderFeed
	seq       C.uint64_t
	frame     []byte
	remaining []byte
	ctx       context.Context
	next      time.Time
	interval  time.Duration
}

var noRender = errors.New("Включи виртуальную камеру в этой Veyra и дождись изображения или выбери захват окна.")

func openFrames(ctx context.Context, fps int) (*renderReader, error) {
	if fps != 30 && fps != 60 && fps != 120 {
		return nil, noRender
	}
	r := &renderReader{ctx: ctx, interval: time.Second / time.Duration(fps)}
	if C.openRender(&r.feed) == 0 {
		return nil, noRender
	}
	r.frame = make([]byte, int(r.feed.size))
	return r, nil
}
func (r *renderReader) close() { C.closeRender(&r.feed) }

// waitFrames (10.7.1) waits for the virtual camera queue: Together turns the
// camera on when "Кадр Veyra" is picked, and the first frame takes a moment.
func waitFrames(ctx context.Context, d time.Duration) bool {
	end := time.Now().Add(d)
	for {
		var f C.RenderFeed
		if C.openRender(&f) != 0 {
			C.closeRender(&f)
			return true
		}
		if ctx.Err() != nil || time.Now().After(end) {
			return false
		}
		time.Sleep(200 * time.Millisecond)
	}
}
func (r *renderReader) Read(b []byte) (int, error) {
	if len(r.remaining) == 0 {
		deadline := time.Now().Add(8 * time.Second) // 14.1: as in VTEncode, Veyra rebuilds its picture for about 3 s
		for {
			if r.ctx.Err() != nil {
				return 0, r.ctx.Err()
			}
			if time.Now().After(deadline) {
				return 0, noRender
			}
			if d := time.Until(r.next); d > 0 {
				time.Sleep(d)
			}
			n := C.copyRender(&r.feed, (*C.uint8_t)(unsafe.Pointer(&r.frame[0])), C.uint32_t(len(r.frame)), &r.seq)
			if n < 0 {
				return 0, noRender
			}
			if n > 0 {
				r.remaining = r.frame
				r.next = time.Now().Add(r.interval)
				break
			}
			time.Sleep(time.Millisecond)
		}
	}
	n := copy(b, r.remaining)
	r.remaining = r.remaining[n:]
	return n, nil
}
func (r *renderReader) args(v vidRequest, base []string) []string {
	a := []string{"-hide_banner", "-nostdin", "-loglevel", "error", "-f", "rawvideo", "-pix_fmt", "nv12", "-video_size", fmt.Sprintf("%dx%d", r.feed.width, r.feed.height), "-framerate", fmt.Sprint(v.FPS), "-i", "pipe:0"}
	for i, x := range base {
		if x == "-an" {
			a = append(a, "-vf", fmt.Sprintf("scale=%d:%d:force_original_aspect_ratio=decrease:force_divisible_by=2,pad=%d:%d:(ow-iw)/2:(oh-ih)/2,format=nv12", v.Height*16/9, v.Height, v.Height*16/9, v.Height))
			return append(a, base[i:]...)
		}
	}
	return nil
}
