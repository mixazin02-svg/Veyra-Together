// SPDX-License-Identifier: GPL-3.0-only

package main

import (
	"os"
	"runtime"
	"syscall"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

// 11.7: the notification is a tray balloon, which Windows 10 and 11 show as a
// toast under the app's own name and icon and keep in the notification centre.
// It needs no AppUserModelID or shortcut, so it works from the portable zip.
// Focus assist and the user's notification settings apply as for any app.

var (
	shell32        = syscall.NewLazyDLL("shell32.dll")
	shellNotify    = shell32.NewProc("Shell_NotifyIconW")
	extractIconEx  = shell32.NewProc("ExtractIconExW")
	createWindowEx = user.NewProc("CreateWindowExW")
	destroyWindow  = user.NewProc("DestroyWindow")
	peekMessage    = user.NewProc("PeekMessageW")
	dispatchMsg    = user.NewProc("DispatchMessageW")
	destroyIcon    = user.NewProc("DestroyIcon")
)

const (
	nimAdd, nimModify, nimDelete, nimSetVersion = 0, 1, 2, 4
	nifIcon, nifTip, nifInfo                    = 0x2, 0x4, 0x10
	niifUser, niifLargeIcon                     = 0x4, 0x20
	notifyIconVersion4                          = 4
	pmRemove                                    = 1
)

type notifyIconData struct {
	Size        uint32
	Wnd         uintptr
	ID          uint32
	Flags       uint32
	CallbackMsg uint32
	Icon        uintptr
	Tip         [128]uint16
	State       uint32
	StateMask   uint32
	Info        [256]uint16
	Version     uint32
	InfoTitle   [64]uint16
	InfoFlags   uint32
	Guid        windows.GUID
	BalloonIcon uintptr
}

var noteQueue = make(chan desktopNote, 4)
var noteWorker = make(chan struct{}, 1)

func appInFront() bool { return veyraFocused() }

// showNote queues first, then starts the loop if none runs: a loop that is
// just ending gives its token back before it looks at the queue, so a note
// is never left behind (11.9.2).
func showNote(n desktopNote) {
	select {
	case noteQueue <- n:
	default: // a burst: the ones already queued say enough
	}
	select {
	case noteWorker <- struct{}{}:
		go notesLoop()
	default:
	}
}

func copyUTF16(dst []uint16, s string) {
	u, _ := windows.UTF16FromString(s)
	if len(u) > len(dst) {
		u = append(u[:len(dst)-1], 0)
	}
	copy(dst, u)
}

// notesLoop owns the hidden window and the tray icon on one locked thread; the
// icon goes away 20 s after the last note. 11.9: so does the thread with its
// window, so no timer wakes the process up between notes.
func notesLoop() {
	defer guard("notesLoop")
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	defer func() {
		<-noteWorker
		// a note that came while this loop was ending gets a new one
		if len(noteQueue) > 0 {
			select {
			case noteWorker <- struct{}{}:
				go notesLoop()
			default:
			}
		}
	}()
	cls, _ := windows.UTF16PtrFromString("STATIC")
	wnd, _, _ := createWindowEx.Call(0, uintptr(unsafe.Pointer(cls)), 0, 0, 0, 0, 0, 0, 0, 0, 0, 0)
	if wnd == 0 {
		for len(noteQueue) > 0 { // no window: drop these rather than retry forever
			<-noteQueue
		}
		return
	}
	defer destroyWindow.Call(wnd)
	var large, small uintptr
	if exe, err := os.Executable(); err == nil {
		p, _ := windows.UTF16PtrFromString(exe)
		extractIconEx.Call(uintptr(unsafe.Pointer(p)), 0, uintptr(unsafe.Pointer(&large)), uintptr(unsafe.Pointer(&small)), 1)
	}
	defer func() {
		for _, h := range []uintptr{large, small} {
			if h != 0 {
				destroyIcon.Call(h)
			}
		}
	}()
	nid := notifyIconData{Wnd: wnd, ID: 0x5654, Flags: nifTip}
	nid.Size = uint32(unsafe.Sizeof(nid))
	if small != 0 {
		nid.Icon, nid.Flags = small, nid.Flags|nifIcon
	}
	copyUTF16(nid.Tip[:], "Veyra Together")
	added := false
	idle := time.NewTimer(time.Hour)
	tick := time.NewTicker(50 * time.Millisecond)
	defer tick.Stop()
	var msg [64]byte
	for {
		select {
		case n := <-noteQueue:
			if !added {
				if r, _, _ := shellNotify.Call(nimAdd, uintptr(unsafe.Pointer(&nid))); r == 0 {
					idle.Reset(20 * time.Second) // Explorer not ready: end the loop in time
					continue
				}
				nid.Version = notifyIconVersion4
				shellNotify.Call(nimSetVersion, uintptr(unsafe.Pointer(&nid)))
				added = true
			}
			b := nid
			b.Flags |= nifInfo
			copyUTF16(b.InfoTitle[:], n.title)
			copyUTF16(b.Info[:], n.body)
			if large != 0 {
				b.BalloonIcon, b.InfoFlags = large, niifUser|niifLargeIcon
			}
			shellNotify.Call(nimModify, uintptr(unsafe.Pointer(&b)))
			idle.Reset(20 * time.Second)
		case <-tick.C:
			for {
				if r, _, _ := peekMessage.Call(uintptr(unsafe.Pointer(&msg[0])), 0, 0, 0, pmRemove); r == 0 {
					break
				}
				dispatchMsg.Call(uintptr(unsafe.Pointer(&msg[0])))
			}
		case <-idle.C:
			if added {
				shellNotify.Call(nimDelete, uintptr(unsafe.Pointer(&nid)))
			}
			return
		}
	}
}
