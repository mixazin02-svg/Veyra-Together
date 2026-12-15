// SPDX-License-Identifier: GPL-3.0-only
package main

import "sync"

var mapKey = user.NewProc("MapVirtualKeyW")

var keyLayout struct {
	sync.Mutex
	vk   map[uint16]uintptr
	tick int
}

// readKeys returns a key test for one poll, or nil while Ctrl, Alt or Win is
// held (the panel ignores those chords too, so Alt+Tab never presses a button).
var readKeys = func() func(keyID) bool {
	if pressed(0x11) || pressed(0x12) || pressed(0x5b) || pressed(0x5c) {
		return nil
	}
	keyLayout.Lock()
	// The layout can change while playing: map scan codes again every second.
	if keyLayout.vk == nil || keyLayout.tick%250 == 0 {
		m := map[uint16]uintptr{}
		for _, k := range append(keyButtons[:], keyAxes[:]...) {
			if k.scan != 0 {
				v, _, _ := mapKey.Call(uintptr(k.scan), 3) // MAPVK_VSC_TO_VK_EX
				m[k.scan] = v
			}
		}
		keyLayout.vk = m
	}
	keyLayout.tick++
	vk := keyLayout.vk
	keyLayout.Unlock()
	return func(k keyID) bool {
		if k.scan != 0 {
			v := vk[k.scan]
			return v != 0 && pressed(v)
		}
		return pressed(uintptr(k.vk))
	}
}
