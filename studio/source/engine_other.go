// SPDX-License-Identifier: GPL-3.0-only
//go:build !windows

package main

// engineStreamReady: the Veyra engine stream exists on Windows only (engine_windows.go).
func engineStreamReady() bool { return false }
