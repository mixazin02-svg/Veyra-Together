// SPDX-License-Identifier: GPL-3.0-only
package main

import (
	"encoding/binary"
	"encoding/json"
	"math"
	"testing"
	"time"

	rtc "github.com/pion/webrtc/v4"
)

func zoneOf(fields ...any) *deadZone {
	z := &deadZone{}
	for i := 0; i < len(fields); i += 2 {
		v := fields[i+1]
		switch fields[i] {
		case "stick":
			f := v.(float64)
			z.Stick = &f
		case "trigger":
			f := v.(float64)
			z.Trigger = &f
		case "shape":
			z.Shape = v.(string)
		}
	}
	return z
}

func axisOf(r report, i int) int16 { return int16(binary.LittleEndian.Uint16(r[4+2*i:])) }

func TestZoneDefaultsMatch8x(t *testing.T) {
	// Missing, malformed or out-of-range settings keep the 8.x behaviour.
	for _, raw := range []string{`null`, `{}`, `{"stick":-1,"trigger":2,"shape":"x"}`} {
		var z *deadZone
		if err := json.Unmarshal([]byte(raw), &z); err != nil {
			t.Fatal(err)
		}
		if c := z.config(); c != defaultZone {
			t.Fatal(raw, c)
		}
	}
	var st sdlState
	st.Axes = [6]int16{3000, -3000, 3500, 0, 100, 0} // 9 % and 11 % deflection
	r := sdlReport(st, defaultZone)
	if axisOf(r, 0) != 0 || axisOf(r, 1) != 0 || axisOf(r, 2) != 3500 || r[2] != 1 {
		t.Fatal("8.x axial 10 %", r)
	}
}

func TestZoneShapes(t *testing.T) {
	// A diagonal at 0.08 per axis: 0.113 from the centre.
	x, y := 0.08, 0.08
	axial := (zoneOf("stick", 0.1, "shape", "axial")).config()
	radial := (zoneOf("stick", 0.1, "shape", "radial")).config()
	scaled := (zoneOf("stick", 0.1, "shape", "scaled")).config()
	if a, b := axial.stickXY(x, y); a != 0 || b != 0 {
		t.Fatal("axial keeps a small diagonal", a, b)
	}
	if a, b := radial.stickXY(x, y); a != x || b != y {
		t.Fatal("radial must pass a diagonal outside the circle unchanged", a, b)
	}
	// Axial zone kills one axis of a large, nearly straight push; radial keeps it.
	if a, _ := axial.stickXY(0.05, 0.9); a != 0 {
		t.Fatal("axial", a)
	}
	if a, _ := radial.stickXY(0.05, 0.9); a != 0.05 {
		t.Fatal("radial", a)
	}
	if a, b := radial.stickXY(0.06, -0.06); a != 0 || b != 0 {
		t.Fatal("radial inside", a, b)
	}
	// Scaled: starts at 0 just outside the zone, full deflection stays full, direction is kept.
	if a, _ := scaled.stickXY(0.1001, 0); a > 0.001 {
		t.Fatal("scaled start", a)
	}
	if a, _ := scaled.stickXY(1, 0); math.Abs(a-1) > 1e-9 {
		t.Fatal("scaled end", a)
	}
	a, b := scaled.stickXY(0.3, 0.4) // m = 0.5 -> (0.5-0.1)/0.9
	if m := math.Hypot(a, b); math.Abs(m-0.4/0.9) > 1e-9 || math.Abs(a/b-0.75) > 1e-9 {
		t.Fatal("scaled magnitude/direction", a, b)
	}
	// Zero zone passes everything.
	none := (zoneOf("stick", 0.0, "shape", "scaled")).config()
	if a, b := none.stickXY(0.01, -0.02); a != 0.01 || b != -0.02 {
		t.Fatal("zero zone", a, b)
	}
}

func TestZoneTriggersAndGate(t *testing.T) {
	z := (zoneOf("stick", 0.2, "trigger", 0.15, "shape", "radial")).config()
	var st sdlState
	st.Axes = [6]int16{0, 0, 0, 0, 4000, 6000} // 12 % and 18 %
	if r := sdlReport(st, z); r[2] != 0 || r[3] != 47 {
		t.Fatal("trigger zone", r[2], r[3])
	}
	// The gate message carries the zone to the SDL3 sender.
	s := &padSender{slot: -1, zone: defaultZone}
	var m fastRequest
	if err := json.Unmarshal([]byte(`{"op":"gate","on":true,"slot":3,"rate":500,"zone":{"stick":0.2,"trigger":0.15,"shape":"radial"}}`), &m); err != nil {
		t.Fatal(err)
	}
	s.gateFor(nil, m.On, m.Slot, m.Rate, m.Zone)
	if s.zone != z {
		t.Fatal("gate zone", s.zone)
	}
	var sent [][]byte
	st.Slot = 3
	st.Axes = [6]int16{6000, 0, 0, 0, 0, 0} // 18 % < 20 % radial
	s.build([]sdlState{st}, true, time.Now(), func(p []byte) bool { sent = append(sent, p); return true })
	if len(sent) != 1 || axisOf(report(sent[0][4:16]), 0) != 0 {
		t.Fatal("zone not applied on the native path", sent)
	}
	s.gateFor(nil, true, 3, 250, nil) // an old panel without zone settings
	if s.zone != defaultZone {
		t.Fatal("old panel must get 8.x zones", s.zone)
	}
}

func TestFastLANHasNoServers(t *testing.T) {
	servers := []rtc.ICEServer{{URLs: []string{"stun:stun.example.org:3478"}}}
	for _, c := range []struct {
		lan  bool
		want int
	}{{true, 0}, {false, 1}} {
		pc, err := fastPC(servers, c.lan, false, false)
		if err != nil {
			t.Fatal(err)
		}
		n := len(pc.GetConfiguration().ICEServers)
		pc.Close()
		if n != c.want {
			t.Fatal("lan", c.lan, "servers", n)
		}
	}
}
