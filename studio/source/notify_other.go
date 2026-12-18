// SPDX-License-Identifier: GPL-3.0-only

//go:build !windows

package main

// Off Windows there is no notification (the tests record them, notify_test.go).
func appInFront() bool     { return false }
func showNote(desktopNote) {}
