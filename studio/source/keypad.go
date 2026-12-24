// SPDX-License-Identifier: GPL-3.0-only
package main

import (
	"context"
	"encoding/binary"
	"time"
)

// Keyboard as a gamepad for the native guest (10.2). The keys are the panel's
// (web/app.js "buttons" and "axes"): physical positions, so a Russian or
// AZERTY layout plays the same way. Letters are given by scan code; the rest
// by virtual key, which does not depend on the layout.

type keyID struct {
	scan uint16 // set-1 scan code of a letter key
	vk   uint16 // virtual key when scan is 0
}

// keyButtons follows padMask: A B X Y LB RB LT RT View Menu LS RS Up Down Left Right.
var keyButtons = [16]keyID{
	{vk: 0x20},                                     // Space → A
	{scan: 0x2e},                                   // C → B
	{scan: 0x2d},                                   // X → X
	{scan: 0x2f},                                   // V → Y
	{scan: 0x10},                                   // Q → LB
	{scan: 0x12},                                   // E → RB
	{vk: 0xa0},                                     // left Shift → LT
	{scan: 0x13},                                   // R → RT
	{vk: 0x08},                                     // Backspace → View
	{vk: 0x0d},                                     // Enter → Menu
	{scan: 0x2c},                                   // Z → left stick
	{scan: 0x21},                                   // F → right stick
	{vk: 0x26}, {vk: 0x28}, {vk: 0x25}, {vk: 0x27}, // arrows → D-pad
}

// keyAxes: pairs of (minus, plus) for LX, LY, RX, RY; LY/RY plus is up, as in the panel.
var keyAxes = [8]keyID{
	{scan: 0x1e}, {scan: 0x20}, // A D
	{scan: 0x1f}, {scan: 0x11}, // S W
	{scan: 0x24}, {scan: 0x26}, // J L
	{scan: 0x25}, {scan: 0x17}, // K I
}

// keyboardReport builds the report the panel would send for these keys.
func keyboardReport(down func(keyID) bool) report {
	var r report
	var bits uint16
	for i, k := range keyButtons {
		if down(k) {
			bits |= padMask[i]
		}
	}
	binary.LittleEndian.PutUint16(r[:2], bits)
	if down(keyButtons[6]) {
		r[2] = 255
	}
	if down(keyButtons[7]) {
		r[3] = 255
	}
	for i := range 4 {
		v := 0
		if down(keyAxes[2*i+1]) {
			v++
		}
		if down(keyAxes[2*i]) {
			v--
		}
		binary.LittleEndian.PutUint16(r[4+2*i:], uint16(int16(32767*v)))
	}
	return r
}

// keyboardPad polls the keyboard while the session runs and the game window
// has the focus, and lays the result over the gamepad (padSender.overlay).
// readKeys is nil where there is no keyboard polling (Linux test builds).
func keyboardPad(ctx context.Context, enabled func() bool, active func() bool) {
	if readKeys == nil {
		return
	}
	t := time.NewTicker(2 * time.Millisecond) // 16.1: was 4
	defer t.Stop()
	defer sender.setOverlay(report{})
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
		}
		var r report
		if active() {
			down := readKeys()
			if gameMenu.keyboard(down, time.Now()) && down != nil && enabled() { // 14.2: the menu first (padmenu.go)
				r = keyboardReport(down)
			}
		}
		// Set every poll: a gate change clears the overlay, a held key must come back.
		sender.setOverlay(r)
	}
}
