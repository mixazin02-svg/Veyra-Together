package main

import (
	"bytes"
	"context"
	rtc "github.com/pion/webrtc/v4"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func TestNative6(t *testing.T) {
	for _, c := range []string{"h264", "hevc", "av1"} {
		a, e := encoderArgs(vidRequest{HWND: 12345, Height: 1080, Rate: 30, Codec: c}, false)
		if e != nil || !strings.Contains(strings.Join(a, " "), "gfxcapture=hwnd=12345:") || !strings.Contains(strings.Join(a, " "), c+"_nvenc") {
			t.Fatal(a, e)
		}
	}
	if _, e := encoderArgs(vidRequest{}, false); e == nil {
		t.Fatal("unscoped capture")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	dir := os.Getenv("VT6_TEST")
	if dir == "" {
		t.Skip("requires FFmpeg")
	}
	cmd := func(name string, args ...string) *exec.Cmd {
		return exec.CommandContext(ctx, filepath.Join(dir, name+".exe"), args...)
	}
	video, err := cmd("ffmpeg", "-v", "error", "-f", "lavfi", "-i", "testsrc2=size=640x360:rate=60", "-frames:v", "120", "-c:v", "libx264", "-preset", "ultrafast", "-tune", "zerolatency", "-g", "30", "-f", "mpegts", "pipe:1").Output()
	if err != nil || len(video) < 10000 {
		t.Fatal(err)
	}
	a, e := nativePC(true)
	if e != nil {
		t.Fatal(e)
	}
	defer a.Close()
	b, e := nativePC(true)
	if e != nil {
		t.Fatal(e)
	}
	defer b.Close()
	got := make(chan []byte, 1)
	b.OnDataChannel(func(d *rtc.DataChannel) {
		var buf bytes.Buffer
		d.OnMessage(func(m rtc.DataChannelMessage) {
			buf.Write(m.Data)
			if buf.Len() >= len(video) {
				got <- buf.Bytes()
			}
		})
	})
	ch, e := a.CreateDataChannel("vt6-video", nil)
	if e != nil {
		t.Fatal(e)
	}
	var counter atomic.Uint64
	ch.OnOpen(func() { go pumpNative(ctx, ch, bytes.NewReader(video), &counter) })
	offer, e := videoDescription(ctx, a, true)
	if e != nil {
		t.Fatal(e)
	}
	if e = applyDescription(b, true, offer); e != nil {
		t.Fatal(e)
	}
	answer, e := videoDescription(ctx, b, false)
	if e != nil {
		t.Fatal(e)
	}
	if e = applyDescription(a, false, answer); e != nil {
		t.Fatal(e)
	}
	select {
	case <-ctx.Done():
		t.Fatal("native transport timeout")
	case data := <-got:
		if !bytes.Equal(data, video) {
			t.Fatal("transport mismatch")
		}
		dec := cmd("ffmpeg", "-v", "error", "-xerror", "-f", "mpegts", "-i", "pipe:0", "-f", "null", "-")
		dec.Stdin = bytes.NewReader(data)
		if out, e := dec.CombinedOutput(); e != nil {
			t.Fatal(e, string(out))
		}
		play := cmd("ffplay", playerArgs(false)...)
		play.Env = append(os.Environ(), "SDL_VIDEODRIVER=dummy", "SDL_RENDER_DRIVER=software")
		play.Stdin = bytes.NewReader(data)
		if out, e := play.CombinedOutput(); e != nil {
			t.Fatal(e, string(out))
		}
		t.Log("Native loopback verified", len(data), "bytes")
	}
}
