// SPDX-License-Identifier: GPL-3.0-only
package main

import (
	"context"
	"testing"
	"time"
)

// On a real Windows: the echo works, the router is looked up, and asking the
// Wi-Fi for silence is harmless where there is none.
func TestHomeLinkWindows(t *testing.T) {
	h, _, err := icmpCreate.Call()
	if h == 0 || h == ^uintptr(0) {
		t.Fatal(err)
	}
	defer icmpClose.Call(h)
	if ms := askRouter(h, [4]byte{127, 0, 0, 1}); ms < 0 || ms > 200 {
		t.Fatal("this PC does not answer itself", ms)
	}
	from := time.Now()
	if ms := askRouter(h, [4]byte{192, 0, 2, 1}); ms >= 0 {
		t.Fatal("an address nobody has answered", ms)
	}
	if took := time.Since(from); took > 2*time.Second {
		t.Fatal("waited", took)
	}
	// GitHub's machines have a virtual card only: looked up here, never in a game
	if ip, via, ok := homeRouter(func(string) bool { return false }); !ok || via == "" || ip == [4]byte{} {
		t.Error("no router among all the cards", ip, via, ok)
	} else {
		t.Log("any router: over", via, "answers in", askRouter(h, ip), "ms")
	}
	ip, via, ok := homeRouter(madeUp)
	t.Log("router", ip, via, ok)
	if ok && (via == "" || ip == [4]byte{}) {
		t.Fatal("half a router")
	}
	quietWifi()()
	ctx, stop := context.WithTimeout(t.Context(), 1500*time.Millisecond)
	defer stop()
	l := &homeLink{}
	homeRun(ctx, l)
	t.Log("asked", l.all, "no answer", l.none)
	if ok && l.all < 2 {
		t.Fatal("asked", l.all)
	}
}
