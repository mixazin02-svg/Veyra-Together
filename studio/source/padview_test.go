// SPDX-License-Identifier: GPL-3.0-only
package main

import (
	"encoding/json"
	"math"
	"strings"
	"testing"
	"time"
)

// TestPadView: what the owner shows from the report equals the guest's own picture.
func TestPadView(t *testing.T) {
	st := sdlState{Buttons: 1<<0 | 1<<5 | 1<<9 | 1<<10 | 1<<12 | 1<<15, Axes: [6]int16{32767, -32768, 0, 16384, 32767, 2000}}
	local := sdlView(st)
	if local.B != uint32(st.Buttons)|1<<6 {
		t.Fatalf("local buttons %b", local.B)
	}
	if local.Ax[0] != 1 || local.Ax[1] != -1 || local.LT != 1 || local.RT > 0.1 {
		t.Fatalf("local %+v", local)
	}
	remote := reportView(sdlReport(st, zoneConfig{}))
	if remote.B != local.B {
		t.Fatalf("remote buttons %b, local %b", remote.B, local.B)
	}
	for i := range 4 {
		if math.Abs(remote.Ax[i]-local.Ax[i]) > 0.002 {
			t.Fatalf("axis %d: remote %v local %v", i, remote.Ax[i], local.Ax[i])
		}
	}
	if math.Abs(remote.LT-local.LT) > 0.01 || math.Abs(remote.RT-local.RT) > 0.01 {
		t.Fatalf("triggers remote %v/%v local %v/%v", remote.LT, remote.RT, local.LT, local.RT)
	}
	// Guide and reserved bits never appear; no -0 in JSON.
	b, _ := json.Marshal(reportView(report{0xff, 0xff}))
	if strings.Contains(string(b), "-0") || !strings.Contains(string(b), `"b":65343`) {
		t.Fatalf("json %s", b)
	}
}

func TestPadViewOps(t *testing.T) {
	var v struct {
		Focus bool           `json:"focus"`
		Pads  []padViewEntry `json:"pads"`
	}
	if err := json.Unmarshal(guest.command([]byte(`{"op":"pad-view"}`)), &v); err != nil || v.Pads == nil {
		t.Fatalf("pad-view: %v %+v", err, v)
	}
	var o struct {
		Age int64 `json:"ageMs"`
	}
	if err := json.Unmarshal(guest.command([]byte(`{"op":"owner-pad"}`)), &o); err != nil || o.Age != -1 {
		t.Fatalf("owner-pad: %v %+v", err, o)
	}
}

// TestOwnerFreshBridge: Veyra's start marks the bridge ended (VeyraPanel(0));
// the owner's session must clear it, or the video stops at once (10.6.1).
func TestOwnerFreshBridge(t *testing.T) {
	old := current
	defer func() { current = old }()
	current = &bridge{ended: true}
	freshBridge()
	if current.ended || current.beat.IsZero() {
		t.Fatalf("bridge still ended: %+v", current.ended)
	}
	current = nil
	freshBridge() // no bridge yet: nothing to do
}

// TestOwnerBeatBeforeReady: the video starts before the session is ready, so
// the owner keeps the bridge alive from the open channel on (10.6.2).
func TestOwnerBeatBeforeReady(t *testing.T) {
	old := current
	defer func() { current = old }()
	current = &bridge{beat: time.Now().Add(-time.Minute)}
	s := &ownerSession{open: true, o: &nativeOwner{}}
	s.second()
	if time.Since(current.beat) > time.Second {
		t.Fatal("beat not refreshed before ready")
	}
}
