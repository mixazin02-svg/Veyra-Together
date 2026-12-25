// SPDX-License-Identifier: GPL-3.0-only
package main

import (
	"encoding/binary"
	"encoding/json"
	"math"
	"time"
)

// 10.6: the gamepad check on the Qt screen. One shape for a local SDL gamepad
// and for the report that reached the owner, so the same picture shows both.
//
//	b:  buttons in Gamepad API order (0 south … 15 right), bits 6/7 are the triggers
//	ax: LX, LY, RX, RY in -1…1, Y down as in SDL
//	lt, rt: 0…1
type padView struct {
	B  uint32     `json:"b"`
	Ax [4]float64 `json:"ax"`
	LT float64    `json:"lt"`
	RT float64    `json:"rt"`
}

const triggerPressed = 0.25

func round3(v float64) float64 { return math.Round(v*1000) / 1000 }

func axis16(v int16) float64 {
	if v < 0 {
		return float64(v) / 32768
	}
	return float64(v) / 32767
}

func (v *padView) triggers() {
	v.LT, v.RT = round3(v.LT), round3(v.RT)
	if v.LT >= triggerPressed {
		v.B |= 1 << 6
	}
	if v.RT >= triggerPressed {
		v.B |= 1 << 7
	}
}

// sdlView is a local gamepad as SDL3 reads it (pads.go).
func sdlView(st sdlState) padView {
	v := padView{B: uint32(st.Buttons) &^ (1<<6 | 1<<7)}
	for i := range 4 {
		v.Ax[i] = round3(axis16(st.Axes[i]))
	}
	v.LT, v.RT = max(0, axis16(st.Axes[4])), max(0, axis16(st.Axes[5]))
	v.triggers()
	return v
}

// reportView is the XInput report the owner received (input.go, padMask).
func reportView(r report) padView {
	var v padView
	bits := binary.LittleEndian.Uint16(r[:2])
	for i, m := range padMask {
		if m != 0 && bits&m != 0 {
			v.B |= 1 << i
		}
	}
	for i := range 4 {
		a := axis16(int16(binary.LittleEndian.Uint16(r[4+2*i:])))
		if i%2 == 1 {
			a = -a // XInput Y is up
		}
		v.Ax[i] = round3(a) + 0 // no -0 in JSON
	}
	v.LT, v.RT = float64(r[2])/255, float64(r[3])/255
	v.triggers()
	return v
}

type padViewEntry struct {
	Tuning  padTuning `json:"tuning"`
	Battery int       `json:"battery"`
	Power   int32     `json:"power"`
	Slot    uint32    `json:"slot"`
	Name    string    `json:"name"`
	Kind    int32     `json:"kind"` // SDL_GamepadType: picks the picture
	VID     uint16    `json:"vid"`
	PID     uint16    `json:"pid"`
	padView
}

// padViewJSON answers {"op":"pad-view"}: every local gamepad, ~30 times a second
// while the check is open. focus is false when Veyra is not the active window:
// SDL samples are gated by focus (pads.go), so the buttons read as released.
func (g *nativeGuest) padViewJSON() []byte {
	padSeen.Store(time.Now().UnixMilli())
	g.watchPads()
	g.mu.Lock()
	list := make([]padViewEntry, 0, len(g.pads))
	for _, p := range g.pads {
		tune, _ := tuningFor(p)
		list = append(list, padViewEntry{Tuning: tune, Battery: p.Battery, Power: p.Power, Slot: p.Slot, Name: p.Name, Kind: p.Kind, VID: p.VID, PID: p.PID, padView: sdlView(p)})
	}
	g.mu.Unlock()
	out, _ := json.Marshal(map[string]any{"focus": padFocused(), "pads": list})
	return out
}

// ownerPadJSON answers {"op":"owner-pad"}: the last state that reached this PC
// from the friend, and how long ago. ageMs is -1 before the first packet.
func ownerPadJSON() []byte {
	res := struct {
		Age int64 `json:"ageMs"`
		padView
	}{Age: -1}
	if b := current; b != nil {
		b.Lock()
		seen, at := b.seen, b.seenAt
		b.Unlock()
		if !at.IsZero() {
			res.Age = time.Since(at).Milliseconds()
			res.padView = reportView(seen)
		}
	}
	out, _ := json.Marshal(res)
	return out
}
