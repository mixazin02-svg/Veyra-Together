package main

import (
	"strings"
	"testing"
)

// The capture is always bound to one window of Veyra, never the desktop.
func TestNative6(t *testing.T) {
	for _, c := range []string{"h264", "hevc", "av1"} {
		a, e := encoderArgs(vidRequest{Live: true, HWND: 12345, Height: 1080, Rate: 30, Codec: c})
		if e != nil || !strings.Contains(strings.Join(a, " "), "gfxcapture=hwnd=12345:") || !strings.Contains(strings.Join(a, " "), c+"_nvenc") {
			t.Fatal(a, e)
		}
	}
	if _, e := encoderArgs(vidRequest{}); e == nil {
		t.Fatal("unscoped capture")
	}
}
