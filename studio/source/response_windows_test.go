// SPDX-License-Identifier: GPL-3.0-only
package main

import (
	"strings"
	"testing"
	"time"

	"golang.org/x/sys/windows"
)

// The event reaches VTPlay by its name, and the clock is a fine one.
func TestResponseEvent(t *testing.T) {
	name := eyeName()
	if name == "" || !hasArg(playerArgs8("gpu", 0, codecH264), "eye="+name) || strings.ContainsAny(name, " \"") {
		t.Fatal(name)
	}
	wide, _ := windows.UTF16PtrFromString(name)
	h, err := windows.OpenEvent(windows.SYNCHRONIZE, false, wide)
	if err != nil {
		t.Fatal(err)
	}
	defer windows.CloseHandle(h)
	for _, on := range []bool{true, false} {
		if !eyeWatch(on) {
			t.Fatal("event", on)
		}
		r, _ := windows.WaitForSingleObject(h, 0)
		if (r == windows.WAIT_OBJECT_0) != on {
			t.Fatal("the player sees", r, on)
		}
	}
	a := eyeClock()
	time.Sleep(20 * time.Millisecond)
	if d := eyeClock() - a; d < 15000 || d > 500000 {
		t.Fatal("20 ms took", d)
	}
}
