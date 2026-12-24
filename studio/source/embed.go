// SPDX-License-Identifier: GPL-3.0-only
package main

import (
	"strconv"
	"sync"
	"sync/atomic"
)

// 10.4: one window. The guest's video is no longer a separate VTPlay window:
// VTPlay makes its window a child of the Veyra window ("parent=<HWND>") and
// the Qt screen tells where it goes (op "view", physical pixels of the
// Veyra client area). "Отдельное окно" brings back the old player window.

var embedOn atomic.Bool

func init() { embedOn.Store(true) }

type viewRect struct {
	X, Y, W, H int32
	Show       bool
}

var playerView struct {
	sync.Mutex
	rect viewRect
	hwnd uintptr // the embedded VTPlay window, 0 when none
}

// setPlayerView records where the video goes and moves the player there.
func setPlayerView(r viewRect) {
	if r.W < 16 || r.H < 16 {
		r.Show = false
	}
	playerView.Lock()
	changed := playerView.rect != r
	playerView.rect = r
	h := playerView.hwnd
	playerView.Unlock()
	if changed && h != 0 {
		placePlayer(h, r)
	}
}

// playerArgs8 builds the VTPlay arguments for raw H.264 or (11.9) H.265,
// embedded or not.
func playerArgs8(mode string, parent uintptr, codec string) []string {
	if codec != codecHEVC && codec != codecAV1 {
		codec = codecH264
	}
	args := []string{mode, codec}
	if parent != 0 {
		args = append(args, "parent="+strconv.FormatUint(uint64(parent), 10))
	}
	// 13.0: «Плавный показ» (GPU output only; VTPlay ignores it otherwise).
	if mode == "gpu" && loadStudio().Smooth {
		args = append(args, "pace")
	}
	if eye := eyeName(); eye != "" {
		args = append(args, "eye="+eye) // 16.1 (response.go)
	}
	return args
}
