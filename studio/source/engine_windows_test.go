package main

import (
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"os"
	"sync/atomic"
	"syscall"
	"testing"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

// fakeEngine plays the patched Veyra's TogetherStream (studio/veyra-patch):
// the same shared memory and the same publish order.
type fakeEngine struct {
	data []byte
	ev   windows.Handle
}

func (f *fakeEngine) u32(off int) *uint32 { return (*uint32)(unsafe.Pointer(&f.data[off])) }
func (f *fakeEngine) u64(off int) *uint64 { return (*uint64)(unsafe.Pointer(&f.data[off])) }

func (f *fakeEngine) publish(au []byte, us uint32) {
	at := atomic.LoadUint64(f.u64(48))
	need := uint64(24+len(au)+7) &^ 7
	off := at % engRing
	end := at
	if engRing-off < need {
		binary.LittleEndian.PutUint32(f.data[engHeader+off:], 0)
		end += engRing - off
		off = 0
	}
	end += need
	atomic.StoreUint64(f.u64(72), end)
	r := f.data[engHeader+off:]
	binary.LittleEndian.PutUint32(r, uint32(len(au)))
	binary.LittleEndian.PutUint32(r[4:], us)
	binary.LittleEndian.PutUint32(r[8:], atomic.LoadUint32(f.u32(28)))
	copy(r[24:], au)
	atomic.StoreUint64(f.u64(48), end)
	windows.SetEvent(f.ev)
}

func TestEngineStream(t *testing.T) {
	pid := os.Getpid()
	name, _ := syscall.UTF16PtrFromString(fmt.Sprintf("Local\\VeyraTogetherStreamV1-%d", pid))
	const size = engHeader + engRing
	h, e := syscall.CreateFileMapping(syscall.InvalidHandle, nil, syscall.PAGE_READWRITE, 0, size, name)
	if e != nil {
		t.Fatal(e)
	}
	defer syscall.CloseHandle(h)
	p, e := syscall.MapViewOfFile(h, syscall.FILE_MAP_WRITE, 0, 0, size)
	if e != nil {
		t.Fatal(e)
	}
	defer syscall.UnmapViewOfFile(p)
	evName, _ := syscall.UTF16PtrFromString(fmt.Sprintf("Local\\VeyraTogetherStreamV1Packet-%d", pid))
	ev, e := windows.CreateEvent(nil, 0, 0, evName)
	if e != nil {
		t.Fatal(e)
	}
	defer windows.CloseHandle(ev)
	f := &fakeEngine{data: unsafe.Slice((*byte)(unsafe.Pointer(p)), size), ev: ev}
	if engineStreamReady() {
		t.Fatal("ready before the magic")
	}
	*f.u32(4), *f.u32(8) = 1, uint32(pid)
	atomic.StoreUint32(f.u32(0), 0x5A545456)
	if !engineStreamReady() {
		t.Fatal("not ready")
	}
	// The next record has 40 bytes before the ring's end: it must wrap.
	atomic.StoreUint64(f.u64(48), engRing-40)

	// 11.9.1: an engine without a codec list takes no H.265 and is not asked.
	if _, e := openEngineStream(context.Background(), 1080, 60, 20, codecHEVC); !errors.Is(e, errEngineHEVC) || atomic.LoadUint32(f.u32(88)) != 0 {
		t.Fatalf("H.265 from an old engine: %v", e)
	}
	// 13.0: nor AV1.
	if _, e := openEngineStream(context.Background(), 1080, 60, 20, codecAV1); !errors.Is(e, errEngineAV1) || atomic.LoadUint32(f.u32(88)) != 0 {
		t.Fatalf("AV1 from an old engine: %v", e)
	}

	// The engine refuses the first session (not NVIDIA, say).
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	refuse := make(chan struct{})
	go func() {
		defer close(refuse)
		for i := 0; i < 400; i++ {
			if s := atomic.LoadUint32(f.u32(88)); s != 0 && atomic.LoadUint32(f.u32(16)) != 0 {
				copy(f.data[128:], "needs an NVIDIA GPU\x00")
				atomic.StoreUint32(f.u32(36), 2)
				atomic.StoreUint32(f.u32(92), s)
				return
			}
			time.Sleep(5 * time.Millisecond)
		}
	}()
	if _, e := openEngineStream(ctx, 720, 60, 20, codecH264); !errors.Is(e, errEngineStream) {
		t.Fatalf("refusal: %v", e)
	}
	<-refuse
	if atomic.LoadUint32(f.u32(16)) != 0 {
		t.Fatal("still asking after a refusal")
	}

	// The second session streams.
	keys := atomic.LoadUint32(f.u32(32))
	go func() {
		for i := 0; i < 400; i++ {
			if s := atomic.LoadUint32(f.u32(88)); s == 2 && atomic.LoadUint32(f.u32(16)) != 0 {
				*f.u32(40), *f.u32(44) = 1280, 720
				atomic.StoreUint32(f.u32(36), 1)
				atomic.StoreUint32(f.u32(92), s)
				return
			}
			time.Sleep(5 * time.Millisecond)
		}
	}()
	es, e := openEngineStream(ctx, 720, 60, 20, codecH264)
	if e != nil {
		t.Fatal(e)
	}
	if *f.u32(20) != 720 || *f.u32(24) != 60 || *f.u32(28) != 20 || atomic.LoadUint32(f.u32(32)) != keys+1 {
		t.Fatalf("request %d %d %d keys %d", *f.u32(20), *f.u32(24), *f.u32(28), atomic.LoadUint32(f.u32(32)))
	}
	units := [][]byte{make([]byte, 100), make([]byte, 7), make([]byte, 300000)}
	for i, u := range units {
		for j := range u {
			u[j] = byte(i*31 + j)
		}
	}
	go func() {
		for i, u := range units {
			time.Sleep(10 * time.Millisecond)
			f.publish(u, uint32(1000+i))
		}
	}()
	for i, u := range units {
		var head [12]byte
		if _, e := io.ReadFull(es, head[:]); e != nil {
			t.Fatal(e)
		}
		n := binary.LittleEndian.Uint32(head[:])
		if int(n) != len(u) || binary.LittleEndian.Uint32(head[4:]) != uint32(1000+i) || binary.LittleEndian.Uint32(head[8:]) != 20 {
			t.Fatalf("record %d: %v", i, head)
		}
		got := make([]byte, n)
		if _, e := io.ReadFull(es, got); e != nil {
			t.Fatal(e)
		}
		if string(got) != string(u) {
			t.Fatalf("record %d differs", i)
		}
	}
	if pos := atomic.LoadUint64(f.u64(48)); pos <= engRing {
		t.Fatalf("no wrap: %d", pos)
	}
	keys = atomic.LoadUint32(f.u32(32))
	es.Write([]byte{0, 10, 200})
	if atomic.LoadUint32(f.u32(32)) != keys+1 || atomic.LoadUint32(f.u32(28)) != 10 {
		t.Fatal("controls")
	}
	// A reader that falls a ring behind skips ahead and asks for a keyframe.
	keys = atomic.LoadUint32(f.u32(32))
	atomic.AddUint64(f.u64(48), 2*engRing)
	atomic.StoreUint64(f.u64(72), atomic.LoadUint64(f.u64(48)))
	type result struct {
		head [12]byte
		e    error
	}
	read := make(chan result, 1)
	go func() {
		var r result
		_, r.e = io.ReadFull(es, r.head[:])
		read <- r
	}()
	for i := 0; atomic.LoadUint32(f.u32(32)) == keys && i < 400; i++ {
		time.Sleep(5 * time.Millisecond)
	}
	if atomic.LoadUint32(f.u32(32)) != keys+1 {
		t.Fatal("no keyframe after the skip")
	}
	f.publish([]byte{9, 9, 9}, 5)
	if r := <-read; r.e != nil || binary.LittleEndian.Uint32(r.head[:]) != 3 {
		t.Fatalf("after the skip: %v %v", r.head, r.e)
	}
	es.Close()
	if atomic.LoadUint32(f.u32(16)) != 0 {
		t.Fatal("still asking after Close")
	}
	if _, e := es.Write([]byte{5}); e == nil {
		t.Fatal("write after Close")
	}

	// 11.9.1: an engine that lists H.265 gets codec 1 with the session.
	atomic.StoreUint32(f.u32(100), 3)
	go func() {
		for i := 0; i < 400; i++ {
			if s := atomic.LoadUint32(f.u32(88)); s == 3 && atomic.LoadUint32(f.u32(16)) != 0 {
				atomic.StoreUint32(f.u32(36), 1)
				atomic.StoreUint32(f.u32(92), s)
				return
			}
			time.Sleep(5 * time.Millisecond)
		}
	}()
	hs, e := openEngineStream(ctx, 1080, 60, 20, codecHEVC)
	if e != nil || atomic.LoadUint32(f.u32(96)) != 1 {
		t.Fatalf("H.265 session: %v codec %d", e, atomic.LoadUint32(f.u32(96)))
	}
	hs.Close()
}
