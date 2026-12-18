// SPDX-License-Identifier: GPL-3.0-only

//go:build !windows

package main

import "sync"

// Off Windows there is no notification; the tests read what would be shown.
var (
	notesMu    sync.Mutex
	notesShown []desktopNote
	inFront    bool
)

func appInFront() bool { return inFront }

func showNote(n desktopNote) {
	notesMu.Lock()
	notesShown = append(notesShown, n)
	notesMu.Unlock()
}
