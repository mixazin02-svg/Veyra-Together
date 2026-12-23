// SPDX-License-Identifier: GPL-3.0-only

package main

import "sync/atomic"

// 11.7: a friend's call or friend request shows a Windows notification when
// Veyra is not the window in front (notify_windows.go); the taskbar button
// still flashes as before (Shell.qml). Nothing is shown during a session.

var notifyEnglish atomic.Bool // the screens' language, sent with the "friends" op

type desktopNote struct {
	title, body  string
	kind, friend string // 14.2: what a click means to the bell (bell.go)
}

func noteOf(body string) desktopNote { return desktopNote{title: "Veyra Together", body: body} }

// callNote is the text for a friend who started a room (kind "host") or waits
// for ours ("want"); requestNote for a friend request.
func callNote(kind, name string, en bool) desktopNote {
	if name == "" {
		name = map[bool]string{false: "Друг", true: "A friend"}[en]
	}
	switch {
	case en && kind == "want":
		return noteOf(name + " is waiting for you to share a game.")
	case en:
		return noteOf(name + " invites you to play.")
	case kind == "want":
		return noteOf("«" + name + "» ждёт, когда вы покажете игру.")
	default:
		return noteOf("«" + name + "» зовёт поиграть.")
	}
}

func requestNote(name string, en bool) desktopNote {
	if en {
		return noteOf(name + " wants to add you as a friend.")
	}
	return noteOf("«" + name + "» хочет добавить вас в друзья.")
}

// The tests see the notifications here instead of on screen (notify_test.go).
var (
	noteHook  func(desktopNote)
	frontHook func() bool
)

// notifyFriend shows n unless a session runs or Veyra is in front.
func (h *callHub) notifyFriend(n desktopNote) {
	front := appInFront
	if frontHook != nil {
		front = frontHook
	}
	if h.busyFn() || front() {
		return
	}
	if noteHook != nil {
		noteHook(n)
		return
	}
	showNote(n)
}
