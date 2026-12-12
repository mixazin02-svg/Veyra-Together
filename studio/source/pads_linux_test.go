package main

import (
	"github.com/ebitengine/purego"
	"os"
	"runtime"
	"testing"
	"time"
	"unsafe"
)

func TestVirtualController(t *testing.T) {
	dir := os.Getenv("VC_SDL_TEST_DIR")
	if dir == "" {
		t.Skip("Set VC_SDL_TEST_DIR to the directory of libSDL3.so.0")
	}
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	h, e := openSDL(dir)
	if e != nil {
		t.Fatal(e)
	}
	s, e := loadPadAPI(h)
	if e != nil {
		t.Fatal(e)
	}
	if !s.Init(gamepadSubsystem) {
		t.Fatal("SDL init")
	}
	reader := padReader{s: s, open: make(map[uint32]sdlPad)}
	defer reader.close()
	type desc struct {
		Version                                       uint32
		Kind, Padding, Vendor, Product, Axes, Buttons uint16
		More                                          [20]byte
		Name                                          *byte
		Other                                         [11]uintptr
	}
	var attach func(*desc) uint32
	var detach func(uint32) bool
	var axis func(uintptr, int32, int16) bool
	var button func(uintptr, int32, bool) bool
	purego.RegisterLibFunc(&attach, h, "SDL_AttachVirtualJoystick")
	purego.RegisterLibFunc(&detach, h, "SDL_DetachVirtualJoystick")
	purego.RegisterLibFunc(&axis, h, "SDL_SetJoystickVirtualAxis")
	purego.RegisterLibFunc(&button, h, "SDL_SetJoystickVirtualButton")
	name := []byte("Connect SDL Test\x00")
	d := desc{Version: uint32(unsafe.Sizeof(desc{})), Kind: 1, Vendor: 0x2dc8, Product: 0x6003, Axes: 6, Buttons: 16, Name: &name[0]}
	motors := make(chan uint32, 4)
	d.Other[5] = purego.NewCallback(func(user uintptr, low, high uint16) uintptr {
		select {
		case motors <- uint32(low)<<16 | uint32(high):
		default:
		}
		return 1
	})
	id := attach(&d)
	if id == 0 {
		t.Fatal("attach")
	}
	now := time.Now()
	reader.poll(now, true)
	p, ok := reader.open[id]
	if !ok {
		t.Fatal("not opened")
	}
	j := s.GetGamepadJoystick(p.ptr)
	if !axis(j, 1, -19000) || !axis(j, 4, 32767) || !button(j, 0, true) || !button(j, 11, true) {
		t.Fatal("virtual input")
	}
	state := func(active bool) sdlState {
		for _, d := range reader.poll(now, active) {
			if d.Slot == id {
				return d
			}
		}
		t.Fatal("lost gamepad")
		return sdlState{}
	}
	st := state(true)
	t.Logf("%+v", st)
	if st.VID != d.Vendor || st.PID != d.Product || st.Axes[1] != -19000 || st.Axes[4] < 30000 || st.Buttons != 4097 {
		t.Fatal("mapping")
	}
	if reset := state(false); reset.Buttons != 0 || reset.Axes != [6]int16{} {
		t.Fatal("focus gate")
	}
	if !s.RumbleGamepad(p.ptr, 0x7fff, 0x5800, 250) {
		t.Fatal("SDL rumble failed")
	}
	select {
	case result := <-motors:
		if result != 0x7fff5800 {
			t.Fatalf("motor output %x", result)
		}
	case <-time.After(time.Second):
		t.Fatal("no motor output")
	}
	if !s.RumbleGamepad(p.ptr, 0, 0, 0) {
		t.Fatal("stop motors")
	}
	select {
	case result := <-motors:
		if result != 0 {
			t.Fatal("motors still running")
		}
	case <-time.After(time.Second):
		t.Fatal("no stop")
	}
	t.Log("SDL rumble and stop OK")
	if !detach(id) {
		t.Fatal("detach")
	}
	reader.poll(now.Add(time.Second), true)
	if _, ok := reader.open[id]; ok {
		t.Fatal("stale handle")
	}
	runtime.KeepAlive(name)
}
