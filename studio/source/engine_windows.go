// SPDX-License-Identifier: GPL-3.0-only
package main

/*
#include <windows.h>
#include <stdint.h>
#include <stdio.h>
typedef struct { HANDLE map, ev; uint8_t *base; } EngineFeed;
// 4096-byte header + 8 MiB ring; layout in studio/veyra-patch/README-RU.md.
static int engineOpen(EngineFeed *f) {
 wchar_t name[96];
 DWORD pid = GetCurrentProcessId();
 swprintf(name, 96, L"Local\\VeyraTogetherStreamV1-%lu", (unsigned long)pid);
 f->map = OpenFileMappingW(FILE_MAP_READ | FILE_MAP_WRITE, FALSE, name);
 swprintf(name, 96, L"Local\\VeyraTogetherStreamV1Packet-%lu", (unsigned long)pid);
 f->ev = OpenEventW(SYNCHRONIZE, FALSE, name);
 if (f->map && f->ev) f->base = (uint8_t *)MapViewOfFile(f->map, FILE_MAP_READ | FILE_MAP_WRITE, 0, 0, 4096 + (8u << 20));
 if (f->base && *(volatile uint32_t *)f->base == 0x5A545456 && *(volatile uint32_t *)(f->base + 4) == 1 && *(volatile uint32_t *)(f->base + 8) == pid) return 1;
 if (f->base) UnmapViewOfFile(f->base);
 if (f->map) CloseHandle(f->map);
 if (f->ev) CloseHandle(f->ev);
 f->base = 0; f->map = f->ev = 0;
 return 0;
}
static void engineClose(EngineFeed *f) {
 if (f->base) UnmapViewOfFile(f->base);
 if (f->map) CloseHandle(f->map);
 if (f->ev) CloseHandle(f->ev);
 f->base = 0; f->map = f->ev = 0;
}
static void engineWait(EngineFeed *f, DWORD ms) { WaitForSingleObject(f->ev, ms); }
static uint32_t engineTick(void) { return GetTickCount(); }
*/
import "C"

import (
	"bytes"
	"context"
	"encoding/binary"
	"errors"
	"sync"
	"sync/atomic"
	"time"
	"unsafe"
)

// 11.0 Zero Copy: a Veyra built with studio/veyra-patch encodes the presented
// picture on the GPU itself (NVENC, TogetherStream) and leaves H.264 access
// units in shared memory. engineStream reads them as VT8 records, the same as
// VTEncode's pipe, so serveRTP sends them unchanged. A stock Veyra has no
// such memory and Together keeps VTEncode with the virtual camera.
const (
	engHeader = 4096
	engRing   = 8 << 20
)

type engineStream struct {
	feed      C.EngineFeed
	ctx       context.Context
	session   uint32
	limit     int
	pos       uint64
	got       time.Time
	remaining []byte
	scratch   []byte // one reader, reused after Read drains remaining
	stop      chan struct{}
	once      sync.Once
	done      sync.WaitGroup
	// mu keeps the mapping while Read or Write use it; Close unmaps under it.
	mu     sync.RWMutex
	closed bool
}

var errEngineStream = errors.New("поток кадра Veyra остановлен")

func (e *engineStream) u32(off uintptr) *uint32 {
	return (*uint32)(unsafe.Add(unsafe.Pointer(e.feed.base), off))
}
func (e *engineStream) u64(off uintptr) *uint64 {
	return (*uint64)(unsafe.Add(unsafe.Pointer(e.feed.base), off))
}

// engineStreamReady: this Veyra can encode the picture for Together (it
// still refuses a GPU without NVENC when the stream starts).
func engineStreamReady() bool {
	var f C.EngineFeed
	if C.engineOpen(&f) == 0 {
		return false
	}
	C.engineClose(&f)
	return true
}

// openEngineStream asks the engine for height (720/1080) at fps and mbps and
// waits for the encoder to open. A refusal comes back with the engine's reason.
// 11.9.1: codec h264 or hevc. An engine before 11.9.1 leaves its codec list
// (offset 100) at 0 and encodes H.264 only: H.265 is then refused at once,
// so the caller takes VTEncode instead. 13.0: av1 likewise from an engine
// that sets bit 2; the GPU (RTX 40 or newer) is NVENC's to refuse.
func openEngineStream(ctx context.Context, height, fps, mbps int, codec string) (*engineStream, error) {
	if height != 720 && height != 1080 {
		height = 1080
	}
	e := &engineStream{ctx: ctx, limit: mbps, stop: make(chan struct{})}
	if C.engineOpen(&e.feed) == 0 {
		return nil, errors.New("эта Veyra без потока Together")
	}
	want, err := engineCodec(atomic.LoadUint32(e.u32(100)), codec)
	if err != nil {
		C.engineClose(&e.feed)
		return nil, err
	}
	atomic.StoreUint32(e.u32(96), want)
	atomic.StoreUint32(e.u32(20), uint32(height))
	atomic.StoreUint32(e.u32(24), uint32(fps))
	atomic.StoreUint32(e.u32(28), uint32(mbps))
	atomic.AddUint32(e.u32(32), 1) // start on a keyframe
	e.session = atomic.AddUint32(e.u32(88), 1)
	e.pos = atomic.LoadUint64(e.u64(48))
	atomic.StoreUint32(e.u32(16), uint32(C.engineTick()))
	e.done.Add(1)
	go func() {
		defer e.done.Done()
		t := time.NewTicker(250 * time.Millisecond)
		defer t.Stop()
		for {
			select {
			case <-e.stop:
				return
			case <-ctx.Done():
				return
			case <-t.C:
				atomic.StoreUint32(e.u32(16), uint32(C.engineTick()))
			}
		}
	}()
	deadline := time.Now().Add(4 * time.Second)
	for {
		if err := e.failed(); err != nil {
			e.Close()
			return nil, err
		}
		if atomic.LoadUint32(e.u32(92)) == e.session && atomic.LoadUint32(e.u32(36)) == 1 {
			e.got = time.Now()
			logEvent("rtp: engine stream %dx%d", atomic.LoadUint32(e.u32(40)), atomic.LoadUint32(e.u32(44)))
			return e, nil
		}
		if ctx.Err() != nil || time.Now().After(deadline) {
			e.Close()
			return nil, errors.New("Veyra не показывает кадры")
		}
		time.Sleep(20 * time.Millisecond)
	}
}

// failed: the engine refused this session (its reason, in English, is logged).
func (e *engineStream) failed() error {
	if atomic.LoadUint32(e.u32(92)) != e.session || atomic.LoadUint32(e.u32(36)) != 2 {
		return nil
	}
	msg := C.GoBytes(unsafe.Add(unsafe.Pointer(e.feed.base), 128), 256)
	if i := bytes.IndexByte(msg, 0); i >= 0 {
		msg = msg[:i]
	}
	logEvent("rtp: engine stream refused: %s", msg)
	return errEngineStream
}

// streamFrames hands off each validated VT8 record synchronously. The reader
// retains its private buffer until WriteSample returns. Never hand Pion a
// reference to shared GPU output the producer might overwrite mid-packet.
func (e *engineStream) streamFrames(elapsed *atomic.Uint64, write frameWriter, stamp func(uint32)) error {
	for {
		e.mu.RLock()
		err := e.fill()
		e.mu.RUnlock()
		if err != nil {
			return err
		}
		record := e.remaining
		e.remaining = nil
		if len(record) <= 12 || len(record) > 12+(16<<20) {
			return errEngineStream
		}
		us := binary.LittleEndian.Uint32(record[4:8])
		elapsed.Add(uint64(us))
		stamp(us)
		if err := write(record[12:]); err != nil {
			return err
		}
	}
}

// Read returns VT8 records: size, encode time in µs, Mbit/s (u32 each), then the access unit.
func (e *engineStream) Read(b []byte) (int, error) {
	if len(e.remaining) == 0 {
		e.mu.RLock()
		err := e.fill()
		e.mu.RUnlock()
		if err != nil {
			return 0, err
		}
	}
	n := copy(b, e.remaining)
	e.remaining = e.remaining[n:]
	return n, nil
}

func (e *engineStream) fill() error {
	for len(e.remaining) == 0 {
		if e.closed {
			return errEngineStream
		}
		if e.ctx.Err() != nil {
			return e.ctx.Err()
		}
		if err := e.failed(); err != nil {
			return err
		}
		written := atomic.LoadUint64(e.u64(48))
		if written == e.pos {
			if time.Since(e.got) > 8*time.Second { // 14.1: 3 s before, less than Veyra needs to change its frame generation
				return errEngineStream
			}
			C.engineWait(&e.feed, 50)
			continue
		}
		if written-e.pos > engRing {
			e.resync(written)
			continue
		}
		off := e.pos % engRing
		left := engRing - off
		if left < 24 {
			e.pos += left
			continue
		}
		rec := unsafe.Slice((*byte)(unsafe.Add(unsafe.Pointer(e.feed.base), engHeader+uintptr(off))), int(left))
		size := uint64(binary.LittleEndian.Uint32(rec))
		if size == 0 {
			e.pos += left
			continue
		}
		need := (24 + size + 7) &^ 7
		if size > engRing/2 || need > left {
			e.resync(written)
			continue
		}
		if uint64(cap(e.scratch)) < 12+size {
			e.scratch = make([]byte, 12+size)
		}
		out := e.scratch[:12+size]
		copy(out[4:12], rec[4:12]) // encode µs, Mbit/s
		binary.LittleEndian.PutUint32(out, uint32(size))
		copy(out[12:], rec[24:24+size])
		if atomic.LoadUint64(e.u64(72))-e.pos > engRing {
			e.resync(atomic.LoadUint64(e.u64(48))) // overwritten while copying
			continue
		}
		e.pos += need
		e.got = time.Now()
		e.remaining = out
	}
	return nil
}

// resync skips what the reader fell behind on and asks for a keyframe.
func (e *engineStream) resync(to uint64) {
	e.pos = to
	atomic.AddUint32(e.u32(32), 1)
}

// Write takes VTEncode's control bytes: a target in Mbit/s, or 0 for a keyframe.
func (e *engineStream) Write(b []byte) (int, error) {
	e.mu.RLock()
	defer e.mu.RUnlock()
	if e.closed {
		return 0, errEngineStream
	}
	for _, x := range b {
		if x == 0 {
			atomic.AddUint32(e.u32(32), 1)
		} else if x >= 3 && int(x) <= e.limit {
			atomic.StoreUint32(e.u32(28), uint32(x))
		}
	}
	return len(b), nil
}

// Close stops asking: the engine closes its encoder within two seconds.
func (e *engineStream) Close() error {
	e.once.Do(func() {
		close(e.stop)
		e.done.Wait()
		e.mu.Lock()
		defer e.mu.Unlock()
		atomic.StoreUint32(e.u32(16), 0)
		e.closed = true
		C.engineClose(&e.feed)
	})
	return nil
}
