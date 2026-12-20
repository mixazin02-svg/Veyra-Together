// SPDX-License-Identifier: GPL-3.0-only
package main

import (
	"context"
	"encoding/json"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"testing"
	"time"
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
	if v := videoChoice(ownerCommand{Height: 1080, FPS: 120, Rate: 40}); v.FPS != 120 { // 13.0
		t.Fatal(v)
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

// 11.9: H.265 goes out only when the owner allows it and the guest lists it;
// an older guest (no "codecs") gets H.264.
func TestOwnerCodec(t *testing.T) {
	for _, c := range []struct{ in, want string }{{"", "auto"}, {"auto", "auto"}, {"h264", "h264"}, {"hevc", "hevc"}, {"av1", "av1"}} {
		if got := validCodec(c.in); got != c.want {
			t.Errorf("validCodec(%q) = %q", c.in, got)
		}
	}
	if g := guestCodecs(true); len(g) != 2 || g[0] != codecHEVC || len(guestCodecs(false)) != 1 {
		t.Fatal("guestCodecs: H.265 only with GPU output")
	}
	if sendCodec("auto", true) != codecHEVC || sendCodec("hevc", true) != codecHEVC || sendCodec("h264", true) != codecH264 || sendCodec("auto", false) != codecH264 || sendCodec("hevc", false) != codecH264 {
		t.Fatal("sendCodec")
	}
	saved := ownerVideo
	t.Cleanup(func() { ownerVideo = saved })
	got := make(chan vidRequest, 1)
	ownerVideo = func(ctx context.Context, b *bridge, r vidRequest, in <-chan vidRequest, emit func(any) bool, fail func(string)) {
		got <- r
	}
	for _, c := range []struct {
		accept, choice, want string
	}{
		{`{"fec":true,"codecs":["av1","hevc","h264"]}`, "auto", codecAV1},
		{`{"fec":true,"codecs":["av1","hevc","h264"]}`, "hevc", codecHEVC},
		{`{"fec":true,"codecs":["hevc","h264"]}`, "auto", codecHEVC},
		{`{"fec":true,"codecs":["hevc","h264"]}`, "h264", codecH264},
		{`{"fec":true}`, "auto", codecH264},
	} {
		var m map[string]json.RawMessage
		json.Unmarshal([]byte(c.accept), &m)
		s := &ownerSession{o: &nativeOwner{}, ctx: context.Background(), vt6: "invited", cfg: ownerConfig{Height: 1080, FPS: 60, Rate: 20, Codec: c.choice}}
		s.vt6Message("accept", m)
		select {
		case r := <-got:
			if r.Codec != c.want || !r.FEC {
				t.Errorf("%s with %s: codec %q", c.accept, c.choice, r.Codec)
			}
		case <-time.After(2 * time.Second):
			t.Fatal("no video start")
		}
		s.video()
	}
	var st ownerState
	json.Unmarshal(guest.command([]byte(`{"op":"owner-set","height":1080,"fps":60,"rate":20,"codec":"hevc"}`)), &st)
	if st.Codec != "hevc" {
		t.Fatalf("owner-set codec: %+v", st.Codec)
	}
	json.Unmarshal(guest.command([]byte(`{"op":"owner-set","height":1080,"fps":60,"rate":20}`)), &st)
	if st.Codec != "auto" {
		t.Fatalf("owner-set without codec: %+v", st.Codec)
	}
}
