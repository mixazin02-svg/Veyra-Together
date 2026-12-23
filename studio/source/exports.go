// SPDX-License-Identifier: GPL-3.0-only
package main

import "C"
import "unsafe"

// One bridge for the lifetime of the Veyra process. No subprocess, no token files.
//
//export VeyraStart
func VeyraStart(out *C.char, capacity C.int) C.int {
	startOnce.Do(func() {
		start()
		tapEarly() // 11.4: Veyra's sound for "Не слышать игру у себя" (audiotap_windows.c)
	})
	// The Qt module (Panel.cpp) expects an address first; until 13.4 it was the panel's.
	data := "http://127.0.0.1:" + playerPort + "/\n" + playerPort + "\n" + playerSecret
	if current == nil || out == nil || int(capacity) <= len(data) {
		return 0
	}
	copy(unsafe.Slice((*byte)(unsafe.Pointer(out)), len(data)+1), data+"\x00")
	return 1
}

//export VeyraPanel
func VeyraPanel(open C.int) {
	if current == nil || ownerActive.Load() {
		return // 10.2: the native owner holds the bridge (owner.go)
	}
	current.Lock()
	defer current.Unlock()
	current.stop()
	current.ended = open == 0
}

// VeyraBell is the whole life of VTBell.exe (14.2, bell.go): it returns when
// the bell is closed.
//
//export VeyraBell
func VeyraBell() C.int {
	defer guard("bell")
	return C.int(bellMain())
}

// VeyraGuest is the native guest's interface for Qt (10.0): a JSON command in
// ({"op":"state"|"start"|"stop"|"pads"|"slot"|"audio"|"rumble", …}), the
// guest state as JSON out. Returns the length written, 0 if out is too small.
//
//export VeyraGuest
func VeyraGuest(in *C.char, out *C.char, capacity C.int) (n C.int) {
	defer guard("VeyraGuest")
	startOnce.Do(start)
	var cmd []byte
	if in != nil {
		cmd = []byte(C.GoString(in))
	}
	res := guest.command(cmd)
	if out == nil || int(capacity) <= len(res) {
		return 0
	}
	copy(unsafe.Slice((*byte)(unsafe.Pointer(out)), len(res)+1), append(res, 0))
	return C.int(len(res))
}
