// SPDX-License-Identifier: GPL-3.0-only
package main

import (
	"fmt"
	"os"
	"sync"
	"unsafe"

	"golang.org/x/sys/windows"
)

// The event that opens VTPlay's eye (player.c). It lives as long as Veyra, so
// every player started by this process knows it.
var eyeEvent = sync.OnceValues(func() (string, windows.Handle) {
	name := fmt.Sprintf(`Local\VeyraTogetherEye-%d`, os.Getpid())
	wide, err := windows.UTF16PtrFromString(name)
	if err != nil {
		return "", 0
	}
	h, err := windows.CreateEvent(nil, 1, 0, wide)
	if h == 0 {
		logEvent("response: no event: %v", err)
		return "", 0
	}
	return name, h
})

func eyeName() string {
	name, _ := eyeEvent()
	return name
}

func eyeWatch(on bool) bool {
	_, h := eyeEvent()
	if h == 0 {
		return false
	}
	if on {
		return windows.SetEvent(h) == nil
	}
	return windows.ResetEvent(h) == nil
}

var (
	qpcNow  = kernel.NewProc("QueryPerformanceCounter")
	qpcRate = sync.OnceValue(func() int64 {
		var f int64
		kernel.NewProc("QueryPerformanceFrequency").Call(uintptr(unsafe.Pointer(&f)))
		return max(f, 1)
	})
)

// eyeClock is VTPlay's clock (micros in player.c). Go's own one can stand still
// for half a millisecond on Windows.
func eyeClock() int64 {
	var t int64
	qpcNow.Call(uintptr(unsafe.Pointer(&t)))
	return int64(float64(t) * (1e6 / float64(qpcRate())))
}
