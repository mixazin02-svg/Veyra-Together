// SPDX-License-Identifier: GPL-3.0-only

package main

import (
	"sync"
	"testing"
)

var (
	notesMu    sync.Mutex
	notesShown []desktopNote
	inFront    bool
)

func init() {
	noteHook = func(n desktopNote) {
		notesMu.Lock()
		notesShown = append(notesShown, n)
		notesMu.Unlock()
	}
	frontHook = func() bool { return inFront }
}

// 11.7: the texts of the Windows notifications, and when none is shown.
func TestNotifyTexts(t *testing.T) {
	if n := callNote("host", "", true); n.body != "A friend invites you to play." {
		t.Fatal(n)
	}
	if n := callNote("want", "Misha", true); n.body != "Misha is waiting for you to share a game." {
		t.Fatal(n)
	}
	if n := requestNote("Миша", false); n.body != "«Миша» хочет добавить вас в друзья." || n.title != "Veyra Together" {
		t.Fatal(n)
	}
	takeNotes()
	busy := false
	h := &callHub{busyFn: func() bool { return busy }}
	h.notifyFriend(requestNote("A", true))
	busy = true
	h.notifyFriend(requestNote("B", true))
	busy, inFront = false, true
	h.notifyFriend(requestNote("C", true))
	inFront = false
	if n := takeNotes(); len(n) != 1 || n[0].body != "A wants to add you as a friend." {
		t.Fatal("only when idle and Veyra is behind other windows", n)
	}
}
