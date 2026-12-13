package main

import (
	"context"
	"encoding/binary"
	"io"
	"os"
	"syscall"
	"testing"
	"unsafe"
)

func TestNative6Render(t *testing.T) {
	name, _ := syscall.UTF16PtrFromString("Local\\VeyraVirtualCameraVideoV2")
	const size = 224 + 6*416
	h, e := syscall.CreateFileMapping(syscall.InvalidHandle, nil, 4, 0, size, name)
	if e != nil {
		t.Fatal(e)
	}
	defer syscall.CloseHandle(h)
	p, e := syscall.MapViewOfFile(h, 2, 0, 0, size)
	if e != nil {
		t.Fatal(e)
	}
	defer syscall.UnmapViewOfFile(p)
	data := unsafe.Slice((*byte)(unsafe.Pointer(p)), size)
	name, _ = syscall.UTF16PtrFromString("Local\\VeyraVirtualCameraFrameMutexV2")
	mu, _, _ := kernel.NewProc("CreateMutexW").Call(0, 0, uintptr(unsafe.Pointer(name)))
	if mu == 0 {
		t.Fatal("mutex")
	}
	defer syscall.CloseHandle(syscall.Handle(mu))
	now, _, _ := kernel.NewProc("GetTickCount").Call()
	put := func(i int, x uint32) { binary.LittleEndian.PutUint32(data[i:], x) }
	put(8, 2)
	put(40, 16)
	put(44, 16)
	put(56, 0x56595241)
	put(60, 2)
	put(68, uint32(now))
	put(80, 1)
	put(16, 640)
	put(648, 1)
	data[672] = 99
	ctx := context.Background()
	if r, e := openFrames(ctx, 60); e == nil {
		r.close()
		t.Fatal("foreign PID")
	}
	put(64, uint32(os.Getpid()))
	r, e := openFrames(ctx, 60)
	if e != nil {
		t.Fatal(e)
	}
	defer r.close()
	b := make([]byte, 384)
	if _, e = io.ReadFull(r, b); e != nil || b[0] != 99 {
		t.Fatal(e, b[0])
	}
	put(80, 2)
	put(20, 0xffffffff)
	if _, e = r.Read(b); e == nil {
		t.Fatal("invalid offset")
	}
}
