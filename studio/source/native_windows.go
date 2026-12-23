package main

import (
	"syscall"
	"unsafe"
)

var user = syscall.NewLazyDLL("user32.dll")

var foreground = user.NewProc("GetForegroundWindow")
var pidFor = user.NewProc("GetWindowThreadProcessId")
var keyDown = user.NewProc("GetAsyncKeyState")

func pressed(k uintptr) bool { x, _, _ := keyDown.Call(k); return x&0x8000 != 0 }
func emergency() bool        { return pressed(0x11) && pressed(0x12) && pressed(0x7b) }

// 14.2 (ask.go): Ctrl+Alt+F11 hands control over or takes it back; F4 alone
// answers the friend's question while Veyra is in front.
func handChord() bool { return pressed(0x11) && pressed(0x12) && pressed(0x7a) }
func askKey() bool {
	return pressed(0x73) && !pressed(0x11) && !pressed(0x12) && !pressed(0x10) && veyraFocused()
}

// Only the current process may own the foreground. No filename probe or
// permission to inspect unrelated processes is needed on the 60 Hz input path.
func foregroundPID() uint32 {
	h, _, _ := foreground.Call()
	if h == 0 {
		return 0
	}
	var id uint32
	tid, _, _ := pidFor.Call(h, uintptr(unsafe.Pointer(&id)))
	if tid == 0 {
		return 0
	}
	return id
}
func focused() bool {
	return acceptsWindow(foregroundPID(), owner.Load(), 0)
}
func veyraFocused() bool {
	id := foregroundPID()
	return id != 0 && id == owner.Load()
}
