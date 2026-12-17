// SPDX-License-Identifier: GPL-3.0-only
package main

import (
	"encoding/json"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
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

// 10.5: quality during the stream: the owner's settings and the friend's requests
// reach the running encoder only while the video plays.
func TestOwnerLiveQuality(t *testing.T) {
	o := &nativeOwner{}
	in := make(chan vidRequest, 2)
	s := &ownerSession{o: o, cfg: ownerConfig{Height: 1080, FPS: 60, Rate: 20}, videoIn: in}
	s.setVideo(videoChoice(ownerCommand{Height: 720, FPS: 30, Rate: 10, Source: "window"}))
	if len(in) != 0 || s.cfg.Height != 720 || s.cfg.FPS != 30 || s.cfg.Source != "window" {
		t.Fatal("before the video only the next start's choice changes", s.cfg)
	}
	s.vt6 = "playing"
	off := false
	s.setVideo(videoChoice(ownerCommand{Height: 1080, FPS: 60, Rate: 35, Auto: &off}))
	if u := <-in; u.Op != "set" || u.Height != 1080 || u.FPS != 60 || u.Rate != 35 || !u.Render || u.Adaptive {
		t.Fatal("set goes to the encoder", u)
	}
	s.vt6Message("quality", map[string]json.RawMessage{"dir": json.RawMessage(`"down"`)})
	if u := <-in; u.Op != "down" || !strings.Contains(o.st.Note, "снизить") {
		t.Fatal("the friend's request goes to the encoder", u, o.st.Note)
	}
	s.vt6Message("quality", map[string]json.RawMessage{"dir": json.RawMessage(`"sideways"`)})
	if len(in) != 0 {
		t.Fatal("unknown requests are dropped")
	}
	if v := videoChoice(ownerCommand{Height: 900, FPS: 45, Rate: 500, Source: "x"}); v.Height != 1080 || v.FPS != 60 || v.Rate != 20 || v.Source != "frame" || v.Manual {
		t.Fatal("defaults for bad values", v)
	}
}

// 11.4: "Звук у вас": the owner's choice to hear the game is kept in
// view.json and shown in the state; the friend's sound does not depend on it.
func TestOwnerHear(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_CACHE_HOME", filepath.Join(home, "cache"))
	t.Setenv("LOCALAPPDATA", home)
	t.Cleanup(func() { ownerHear.Store(true) })
	hearLoaded = sync.Once{}
	ownerHear.Store(true)
	var st ownerState
	json.Unmarshal(guest.command([]byte(`{"op":"owner-state"}`)), &st)
	if !st.Hear || st.Mute != "" {
		t.Fatalf("default: %+v", st)
	}
	json.Unmarshal(guest.command([]byte(`{"op":"owner-hear","on":false}`)), &st)
	if st.Hear || readView().Hear != "off" {
		t.Fatalf("off: hear %v view %q", st.Hear, readView().Hear)
	}
	// a new start of Veyra reads the choice back
	hearLoaded = sync.Once{}
	ownerHear.Store(true)
	loadHear()
	if ownerHear.Load() {
		t.Fatal("the choice was not kept")
	}
	json.Unmarshal(guest.command([]byte(`{"op":"owner-hear","on":true}`)), &st)
	if !st.Hear || readView().Hear != "" {
		t.Fatalf("on: hear %v view %q", st.Hear, readView().Hear)
	}
}
