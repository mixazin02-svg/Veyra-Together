// SPDX-License-Identifier: GPL-3.0-only

package main

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"
)

// 14.2: the Windows side of the bell (bell.go): the names the two programs
// find each other by, the start with Windows, and the icon near the clock.

// All of this belongs to one signed-in user, hence Local.
const (
	bellOpenName  = `Local\VeyraTogetherOpen`      // a mutex: Veyra is open
	bellOnceName  = `Local\VeyraTogetherBell`      // a mutex: a bell runs
	bellQuitName  = `Local\VeyraTogetherBellQuit`  // an event: the bell has to go
	bellQuietName = `Local\VeyraTogetherBellQuiet` // an event: the bell does not listen now
	bellRunKey    = `Software\Microsoft\Windows\CurrentVersion\Run`
	bellRunValue  = "Veyra Together"
)

func wide(s string) *uint16 { p, _ := windows.UTF16PtrFromString(s); return p }

func bellExe() string {
	if exe, err := os.Executable(); err == nil && strings.EqualFold(filepath.Base(exe), "VTBell.exe") {
		return exe
	}
	root, err := installRoot()
	if err != nil {
		return ""
	}
	return filepath.Join(root, "app", "VTBell.exe")
}

func bellCan() bool {
	exe := bellExe()
	if exe == "" {
		return false
	}
	_, err := os.Stat(exe)
	return err == nil
}

var bellOpen windows.Handle

// bellHold says for the life of this process that Veyra is open.
func bellHold() {
	if h, _ := windows.CreateMutex(nil, false, wide(bellOpenName)); h != 0 {
		bellOpen = h
	}
}

func mutexThere(name string) bool {
	h, err := windows.OpenMutex(windows.SYNCHRONIZE, false, wide(name))
	if err == nil {
		windows.CloseHandle(h)
		return true
	}
	return errors.Is(err, windows.ERROR_ACCESS_DENIED) // there, but started as administrator
}

func bellRunning() bool { return mutexThere(bellOnceName) }

func bellQuit(wait time.Duration) bool {
	h, err := windows.OpenEvent(windows.EVENT_MODIFY_STATE, false, wide(bellQuitName))
	if err == nil {
		windows.SetEvent(h)
		windows.CloseHandle(h)
	}
	for end := time.Now().Add(wait); bellRunning(); time.Sleep(50 * time.Millisecond) {
		if time.Now().After(end) {
			return false
		}
	}
	return true
}

// bellHush waits until a running bell has stopped listening.
func bellHush(wait time.Duration) {
	if !bellRunning() {
		return
	}
	h, err := windows.OpenEvent(windows.SYNCHRONIZE, false, wide(bellQuietName))
	if err != nil {
		return
	}
	defer windows.CloseHandle(h)
	windows.WaitForSingleObject(h, uint32(wait/time.Millisecond))
}

// bellStart runs VTBell.exe on its own: it outlives Veyra, and what Veyra's
// start put into the environment is not for the Veyra it opens later.
func bellStart() error {
	exe := bellExe()
	start := func(flags uint32) error {
		c := exec.Command(exe)
		c.Dir = os.Getenv("SystemRoot")
		for _, v := range os.Environ() {
			if up := strings.ToUpper(v); !strings.HasPrefix(up, "VEYRA_") && !strings.HasPrefix(up, "QT_") && !strings.HasPrefix(up, "QML") {
				c.Env = append(c.Env, v)
			}
		}
		c.SysProcAttr = &syscall.SysProcAttr{CreationFlags: flags}
		if err := c.Start(); err != nil {
			return err
		}
		return c.Process.Release()
	}
	const detached, breakaway = 0x00000008, 0x01000000
	if err := start(detached | breakaway); err != nil {
		return start(detached)
	}
	return nil
}

func bellAuto() (bool, string) {
	k, err := registry.OpenKey(registry.CURRENT_USER, bellRunKey, registry.QUERY_VALUE)
	if err != nil {
		return false, ""
	}
	defer k.Close()
	v, _, err := k.GetStringValue(bellRunValue)
	return err == nil, strings.Trim(v, `"`)
}

func setBellAuto(on bool) error {
	k, _, err := registry.CreateKey(registry.CURRENT_USER, bellRunKey, registry.SET_VALUE)
	if err != nil {
		return err
	}
	defer k.Close()
	if on {
		return k.SetStringValue(bellRunValue, `"`+bellExe()+`"`)
	}
	if err = k.DeleteValue(bellRunValue); errors.Is(err, registry.ErrNotExist) {
		return nil
	}
	return err
}

// ---- the icon near the clock ---------------------------------------------------

var (
	registerClass   = user.NewProc("RegisterClassExW")
	defWindowProc   = user.NewProc("DefWindowProcW")
	getMessage      = user.NewProc("GetMessageW")
	postMessage     = user.NewProc("PostMessageW")
	postQuit        = user.NewProc("PostQuitMessage")
	setTimer        = user.NewProc("SetTimer")
	registerMessage = user.NewProc("RegisterWindowMessageW")
	createPopupMenu = user.NewProc("CreatePopupMenu")
	appendMenu      = user.NewProc("AppendMenuW")
	trackPopupMenu  = user.NewProc("TrackPopupMenu")
	destroyMenu     = user.NewProc("DestroyMenu")
	setForeground   = user.NewProc("SetForegroundWindow")
	getCursorPos    = user.NewProc("GetCursorPos")
	shellExecute    = shell32.NewProc("ShellExecuteW")
)

const (
	wmDestroy, wmEndSession, wmContextMenu, wmTimer = 0x02, 0x16, 0x7b, 0x113
	wmTray, wmNote                                  = 0x8001, 0x8002 // WM_APP+
	ninSelect, ninKeySelect, ninBalloonClick        = 0x400, 0x401, 0x405
	nifMessage, nifShowTip                          = 0x1, 0x80
	mfString, mfChecked, mfSeparator                = 0x0, 0x8, 0x800
	tpmReturnCmd, tpmRightButton, tpmNoNotify       = 0x100, 0x2, 0x80
)

type bellWindow struct {
	bell
	wnd     uintptr
	nid     notifyIconData
	large   uintptr
	added   bool
	created uintptr // the message Explorer sends when its taskbar is new
	quit    windows.Handle
	quiet   windows.Handle
	mode    string
	veyra   bool
	tip     string
	turns   int
	notes   chan desktopNote
}

// bellMain is the whole life of VTBell.exe. It runs on the thread that called
// VeyraBell, which owns the window.
func bellMain() int {
	once, err := windows.CreateMutex(nil, false, wide(bellOnceName))
	if once == 0 || errors.Is(err, windows.ERROR_ALREADY_EXISTS) {
		return 0 // one is enough
	} // held to the very end: whoever waits for it may then replace the files
	w := &bellWindow{bell: bell{make: bellHub, began: time.Now().Format(time.RFC3339) + " " + togetherVersion}, mode: readBell().Mode, notes: make(chan desktopNote, 4)}
	if !bellWanted(w.mode) {
		return 0
	}
	w.quit, _ = windows.CreateEvent(nil, 1, 0, wide(bellQuitName))
	w.quiet, _ = windows.CreateEvent(nil, 1, 1, wide(bellQuietName))
	defer windows.CloseHandle(w.quit)
	defer windows.CloseHandle(w.quiet)
	exe, _ := os.Executable()
	bellFile("bell-run.json", bellInfo{togetherVersion, exe, os.Getpid()}, true)
	defer bellForget("bell-run.json")
	slowBell()
	noteHook = func(n desktopNote) {
		select {
		case w.notes <- n:
			postMessage.Call(w.wnd, wmNote, 0, 0)
		default:
		}
	}
	frontHook = func() bool { return false }
	if !w.open(exe) {
		return 1
	}
	logEvent("bell: started")
	w.turn()
	var msg [8]uint64 // MSG, aligned
	for {
		r, _, _ := getMessage.Call(uintptr(unsafe.Pointer(&msg[0])), 0, 0, 0)
		if int32(r) <= 0 {
			break
		}
		dispatchMsg.Call(uintptr(unsafe.Pointer(&msg[0])))
	}
	w.keep(false, false)
	time.Sleep(400 * time.Millisecond) // "bye" goes out
	logEvent("bell: closed")
	w.save()
	return 0
}

type wndClassEx struct {
	Size, Style                        uint32
	Proc                               uintptr
	ClsExtra, WndExtra                 int32
	Instance, Icon, Cursor, Background uintptr
	MenuName, ClassName                *uint16
	IconSm                             uintptr
}

func (w *bellWindow) open(exe string) bool {
	cls := wndClassEx{Proc: syscall.NewCallback(w.proc), ClassName: wide("VeyraTogetherBell")}
	cls.Size = uint32(unsafe.Sizeof(cls))
	registerClass.Call(uintptr(unsafe.Pointer(&cls)))
	w.created, _, _ = registerMessage.Call(uintptr(unsafe.Pointer(wide("TaskbarCreated"))))
	w.wnd, _, _ = createWindowEx.Call(0, uintptr(unsafe.Pointer(cls.ClassName)), uintptr(unsafe.Pointer(wide("Veyra Together"))), 0, 0, 0, 0, 0, 0, 0, 0, 0)
	if w.wnd == 0 {
		return false
	}
	var small uintptr
	extractIconEx.Call(uintptr(unsafe.Pointer(wide(exe))), 0, uintptr(unsafe.Pointer(&w.large)), uintptr(unsafe.Pointer(&small)), 1)
	w.nid = notifyIconData{Wnd: w.wnd, ID: 0x5655, Flags: nifMessage | nifTip | nifShowTip, CallbackMsg: wmTray, Icon: small}
	w.nid.Size = uint32(unsafe.Sizeof(w.nid))
	if small != 0 {
		w.nid.Flags |= nifIcon
	}
	setTimer.Call(w.wnd, 1, 500, 0)
	return true
}

// icon puts the icon near the clock. After signing in the taskbar may come
// later than we do: turn tries again.
func (w *bellWindow) icon() {
	if r, _, _ := shellNotify.Call(nimAdd, uintptr(unsafe.Pointer(&w.nid))); r == 0 {
		return
	}
	w.added = true
	w.nid.Version = notifyIconVersion4
	shellNotify.Call(nimSetVersion, uintptr(unsafe.Pointer(&w.nid)))
}

// turn looks twice a second what is wanted: is Veyra open, was the bell
// switched off, has a newer one come.
func (w *bellWindow) turn() {
	if s, _ := windows.WaitForSingleObject(w.quit, 0); s == windows.WAIT_OBJECT_0 {
		destroyWindow.Call(w.wnd)
		return
	}
	if w.turns%4 == 0 {
		w.mode = bellMode(w.mode)
		if !bellWanted(w.mode) {
			destroyWindow.Call(w.wnd)
			return
		}
	}
	w.veyra = mutexThere(bellOpenName)
	ring := w.mode == "on" && !w.veyra
	switch changed := w.keep(ring, w.veyra); {
	case w.hub != nil:
		windows.ResetEvent(w.quiet)
	case changed: // the address at the meeting server is free once the line is closed
		time.AfterFunc(300*time.Millisecond, func() { windows.SetEvent(w.quiet) })
	default:
		windows.SetEvent(w.quiet)
	}
	if w.turns%20 == 10 {
		w.save()
	}
	if !w.added && w.turns%6 == 0 {
		w.icon()
	}
	w.turns++
	en := readViewLang(w.turns)
	notifyEnglish.Store(en)
	if tip := bellTip(w.mode, w.veyra, en); tip != w.tip && w.added {
		w.tip = tip
		w.nid.Tip = [128]uint16{}
		copyUTF16(w.nid.Tip[:], tip)
		shellNotify.Call(nimModify, uintptr(unsafe.Pointer(&w.nid)))
	}
}

var bellLang bool

func readViewLang(turn int) bool {
	if turn%20 == 1 {
		bellLang = readView().Lang == "en"
	}
	return bellLang
}

func (w *bellWindow) proc(wnd, msg, wp, lp uintptr) uintptr {
	defer guard("bell-window")
	switch msg {
	case wmTimer:
		w.turn()
		return 0
	case wmNote:
		select {
		case n := <-w.notes:
			w.show(n)
		default:
		}
		return 0
	case wmTray:
		switch lp & 0xffff {
		case ninSelect, ninKeySelect:
			w.launch()
		case ninBalloonClick:
			w.errand()
			w.launch()
		case wmContextMenu:
			w.menu()
		}
		return 0
	case wmEndSession:
		if wp != 0 {
			w.keep(false, false)
		}
		return 0
	case wmDestroy:
		if w.added {
			shellNotify.Call(nimDelete, uintptr(unsafe.Pointer(&w.nid)))
		}
		postQuit.Call(0)
		return 0
	case w.created:
		w.added, w.tip = false, ""
		w.icon()
		return 0
	}
	r, _, _ := defWindowProc.Call(wnd, msg, wp, lp)
	return r
}

func (w *bellWindow) show(n desktopNote) {
	if !w.added {
		w.icon()
	}
	w.last = n
	b := w.nid
	b.Flags = nifInfo
	copyUTF16(b.InfoTitle[:], n.title)
	copyUTF16(b.Info[:], n.body)
	if w.large != 0 {
		b.BalloonIcon, b.InfoFlags = w.large, niifUser|niifLargeIcon
	}
	r, _, _ := shellNotify.Call(nimModify, uintptr(unsafe.Pointer(&b)))
	logEvent("bell: %s, shown %v", n.kind, r != 0)
}

// launch opens Veyra; a Veyra that is open already comes to the front by itself.
func (w *bellWindow) launch() {
	exe, err := os.Executable()
	if err != nil {
		return
	}
	root := filepath.Dir(filepath.Dir(exe))
	r, _, _ := shellExecute.Call(0, uintptr(unsafe.Pointer(wide("open"))), uintptr(unsafe.Pointer(wide(filepath.Join(root, "Veyra.exe")))), 0, uintptr(unsafe.Pointer(wide(root))), 1)
	if r <= 32 {
		logEvent("bell: Veyra.exe did not start: %d", r)
	}
}

func (w *bellWindow) menu() {
	m, _, _ := createPopupMenu.Call()
	if m == 0 {
		return
	}
	defer destroyMenu.Call(m)
	en := readView().Lang == "en"
	add := func(id int, ru, english string, on bool) {
		if en {
			ru = english
		}
		flags := mfString
		if on {
			flags |= mfChecked
		}
		appendMenu.Call(m, uintptr(flags), uintptr(id), uintptr(unsafe.Pointer(wide(ru))))
	}
	auto, _ := bellAuto()
	add(1, "Открыть Veyra Together", "Open Veyra Together", false)
	appendMenu.Call(m, mfSeparator, 0, 0)
	add(2, "Не беспокоить", "Do not disturb", w.mode == "quiet")
	add(3, "Запускать вместе с Windows", "Start with Windows", auto)
	appendMenu.Call(m, mfSeparator, 0, 0)
	add(4, "Закрыть до следующего запуска Veyra", "Close until Veyra starts again", false)
	var at [2]int32
	getCursorPos.Call(uintptr(unsafe.Pointer(&at)))
	setForeground.Call(w.wnd) // or the menu stays open after a click elsewhere
	id, _, _ := trackPopupMenu.Call(m, tpmReturnCmd|tpmRightButton|tpmNoNotify, uintptr(at[0]), uintptr(at[1]), 0, w.wnd, 0)
	postMessage.Call(w.wnd, 0, 0, 0)
	switch id {
	case 1:
		w.launch()
	case 2:
		mode := map[bool]string{true: "on", false: "quiet"}[w.mode == "quiet"]
		if bellFile("bell.json", bellChoice{mode}, true) {
			w.mode = mode
			w.turn()
		}
	case 3:
		if err := setBellAuto(!auto); err != nil {
			logEvent("bell autostart: %v", err)
		}
	case 4:
		destroyWindow.Call(w.wnd)
	}
}
