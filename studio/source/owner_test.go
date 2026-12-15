// SPDX-License-Identifier: GPL-3.0-only
package main

import (
	"encoding/json"
	"regexp"
	"testing"
)

func TestOwnerCommand(t *testing.T) {
	var st ownerState
	if json.Unmarshal(guest.command([]byte(`{"op":"owner-state"}`)), &st) != nil || st.Phase != "idle" || st.Height != 1080 || st.Bitrate != 20 || st.Source != "frame" {
		t.Fatalf("idle state %+v", st)
	}
	// Commands for a session that does not run are ignored.
	guest.command([]byte(`{"op":"owner-approve"}`))
	guest.command([]byte(`{"op":"owner-arm","on":true}`))
	if ownerActive.Load() {
		t.Fatal("owner active without a room")
	}
	for i := 0; i < 50; i++ {
		if c := roomCode(); !regexp.MustCompile(`^\d{6}$`).MatchString(c) {
			t.Fatalf("room code %q", c)
		}
	}
	guest.command([]byte(`{"op":"owner-stop"}`))
	json.Unmarshal(guest.command([]byte(`{"op":"owner-state"}`)), &st)
	if st.Phase != "idle" || ownerActive.Load() {
		t.Fatalf("stop without a room: %+v", st)
	}
}
