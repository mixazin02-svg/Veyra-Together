package main

import (
	"bytes"
	"context"
	rtc "github.com/pion/webrtc/v4"
	"github.com/pion/webrtc/v4/pkg/media"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func TestNative6RTP(t *testing.T) {
	s := rateState{rate: 16, limit: 16}
	if s.feedback(8) || !s.feedback(8) || s.rate != 12 {
		t.Fatal(s)
	}
	for i := 0; i < 60; i++ {
		s.feedback(0)
	}
	if s.rate != 16 {
		t.Fatal(s)
	}
	for _, c := range []string{"h264", "av1"} {
		t.Run(c, func(t *testing.T) {
			args, e := encoderArgs(vidRequest{RTP: true, HWND: 1, Height: 1080, FPS: 120, Rate: 30, Codec: c})
			if e != nil || !strings.Contains(strings.Join(args, " "), "max_framerate=120") {
				t.Fatal(args, e)
			}
			ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
			defer cancel()
			enc := []string{"-c:v", "libx264", "-preset", "ultrafast", "-threads", "1", "-f", "h264"}
			if c == "av1" {
				enc = []string{"-c:v", "libaom-av1", "-cpu-used", "8", "-usage", "realtime", "-f", "ivf"}
			}
			args = append([]string{"-v", "error", "-f", "lavfi", "-i", "testsrc2=size=160x96:rate=60", "-frames:v", "10"}, enc...)
			cmd := exec.CommandContext(ctx, filepath.Join(os.Getenv("VT6_TEST"), "ffmpeg.exe"), append(args, "pipe:1")...)
			cmd.Stderr = os.Stderr
			data, e := cmd.Output()
			if e != nil {
				t.Fatal(e)
			}
			a, track, _, _, e := mediaPCStamped(true, true, false, c, nil, newPacer(), nil)
			if e != nil {
				t.Fatal(e)
			}
			defer a.Close()
			b, e := rtpGuestWithConfig(true, false, mediaConfig(true, nil))
			if e != nil {
				t.Fatal(e)
			}
			defer b.Close()
			got := make(chan bool, 1)
			b.OnTrack(func(tr *rtc.TrackRemote, _ *rtc.RTPReceiver) {
				for {
					p, _, e := tr.ReadRTP()
					if e != nil {
						return
					}
					if p.Marker {
						got <- true
						return
					}
				}
			})
			offer, e := videoDescription(ctx, a, true)
			if e != nil {
				t.Fatal(e)
			}
			if e = b.SetRemoteDescription(rtc.SessionDescription{Type: rtc.SDPTypeOffer, SDP: offer}); e != nil {
				t.Fatal(e)
			}
			answer, e := videoDescription(ctx, b, false)
			if e != nil {
				t.Fatal(e)
			}
			if e = a.SetRemoteDescription(rtc.SessionDescription{Type: rtc.SDPTypeAnswer, SDP: answer}); e != nil {
				t.Fatal(e)
			}
			for a.ConnectionState() != rtc.PeerConnectionStateConnected {
				if ctx.Err() != nil {
					t.Fatal(ctx.Err())
				}
				time.Sleep(10 * time.Millisecond)
			}
			n := 0
			e = readFrames(bytes.NewReader(data), c, func(f []byte) error { n++; return track.WriteSample(media.Sample{Data: f, Duration: time.Second / 60}) })
			if e != io.EOF || n != 10 {
				t.Fatal(n, e)
			}
			select {
			case <-got:
				t.Log("SRTP", c, n)
			case <-ctx.Done():
				t.Fatal("no RTP")
			}
		})
	}
}

func TestNative6Live(t *testing.T) {
	var elapsed atomic.Uint64
	var got []byte
	accept := func(b []byte) error { got = append(got, b...); return nil }
	record := []byte{2, 0, 0, 0, 99, 0, 0, 0, 16, 0, 0, 0, 1, 2}
	if e := readLive(bytes.NewReader(record), &elapsed, accept); e != io.EOF || elapsed.Load() != 99 || !bytes.Equal(got, []byte{1, 2}) {
		t.Fatal(e, elapsed.Load(), got)
	}
	for _, bad := range [][]byte{record[:13], make([]byte, 12), bytes.Repeat([]byte{255}, 12)} {
		if e := readLive(bytes.NewReader(bad), &elapsed, accept); e == nil || e == io.EOF {
			t.Fatal("invalid packet accepted")
		}
	}
}
