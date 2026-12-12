// SPDX-License-Identifier: GPL-3.0-only
package main

import "C"
import "unsafe"

// One bridge for the lifetime of the Veyra process. No subprocess, no token files.
//
//export VeyraStart
func VeyraStart(out *C.char, capacity C.int) C.int {
	startOnce.Do(start)
	data := uiURL + "\n" + playerPort + "\n" + playerSecret
	if current == nil || out == nil || int(capacity) <= len(data) {
		return 0
	}
	copy(unsafe.Slice((*byte)(unsafe.Pointer(out)), len(data)+1), data+"\x00")
	return 1
}

//export VeyraPanel
func VeyraPanel(open C.int) {
	if current == nil {
		return
	}
	current.Lock()
	defer current.Unlock()
	current.stop()
	current.ended = open == 0
}
