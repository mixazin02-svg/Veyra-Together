// SPDX-License-Identifier: GPL-3.0-only
package main

/*
#cgo LDFLAGS: -lole32
int vt_tap_install(void);
void vt_tap_set(int tap, int mute);
int vt_tap_read(short *out, int max);
int vt_tap_age_ms(void);
*/
import "C"

import (
	"sync"
	"time"
	"unsafe"
)

// 11.4: Veyra's own sound, taken in the process (audiotap_windows.c).

var tapOnce sync.Once
var tapReady bool

func tapInstall() bool {
	tapOnce.Do(func() { tapReady = C.vt_tap_install() == 1 })
	return tapReady
}

func tapSet(tap, mute bool) {
	b := func(v bool) C.int {
		if v {
			return 1
		}
		return 0
	}
	C.vt_tap_set(b(tap), b(mute))
}

// tapRead fills buf with stereo s16 frames and returns how many.
func tapRead(buf []int16) int {
	if len(buf) < 2 {
		return 0
	}
	return int(C.vt_tap_read((*C.short)(unsafe.Pointer(&buf[0])), C.int(len(buf)/2)))
}

// tapAge is how long ago Veyra's stream gave frames; -1 never.
func tapAge() time.Duration {
	ms := int(C.vt_tap_age_ms())
	if ms < 0 {
		return -1
	}
	return time.Duration(ms) * time.Millisecond
}

// tapEarly installs the hooks when VeyraLink starts, before Veyra opens the
// sound of a stream: a stream opened earlier keeps playing unseen until
// Veyra opens it again.
func tapEarly() {
	go func() {
		defer guard("audio-tap")
		if !tapInstall() {
			logEvent("audio tap: not installed")
		}
	}()
}
