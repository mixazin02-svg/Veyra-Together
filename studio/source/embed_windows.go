// SPDX-License-Identifier: GPL-3.0-only
package main

import (
	"context"
	"syscall"
	"time"
	"unsafe"
)

var (
	findWindowEx  = user.NewProc("FindWindowExW")
	setWindowPos  = user.NewProc("SetWindowPos")
	showWindow    = user.NewProc("ShowWindow")
	windowProcess = user.NewProc("GetWindowThreadProcessId")
)

// embedParent is the Veyra window for the guest's player, 0 for a separate window.
func embedParent() uintptr {
	if !embedOn.Load() {
		return 0
	}
	return veyraWindow()
}

// adoptPlayer finds the child window VTPlay made inside parent and keeps it
// at the place the Qt screen asked for, until the player exits.
func adoptPlayer(ctx context.Context, parent uintptr, pid uint32) {
	class, _ := syscall.UTF16PtrFromString("TogetherVideo8")
	var h uintptr
	for i := 0; i < 100 && h == 0; i++ {
		var after uintptr
		for {
			c, _, _ := findWindowEx.Call(parent, after, uintptr(unsafe.Pointer(class)), 0)
			if c == 0 {
				break
			}
			var owner uint32
			windowProcess.Call(c, uintptr(unsafe.Pointer(&owner)))
			if owner == pid {
				h = c
				break
			}
			after = c
		}
		if h == 0 {
			select {
			case <-ctx.Done():
				return
			case <-time.After(50 * time.Millisecond):
			}
		}
	}
	if h == 0 {
		logEvent("embed: no player window in Veyra")
		return
	}
	playerView.Lock()
	playerView.hwnd = h
	r := playerView.rect
	playerView.Unlock()
	placePlayer(h, r)
	logEvent("embed: player inside Veyra")
	<-ctx.Done()
	playerView.Lock()
	if playerView.hwnd == h {
		playerView.hwnd = 0
	}
	playerView.Unlock()
}

func placePlayer(h uintptr, r viewRect) {
	const (
		swpNoActivate = 0x0010
		swpShow       = 0x0040
		swHide        = 0
	)
	if !r.Show {
		showWindow.Call(h, swHide)
		return
	}
	setWindowPos.Call(h, 0, uintptr(r.X), uintptr(r.Y), uintptr(r.W), uintptr(r.H), swpNoActivate|swpShow)
}
