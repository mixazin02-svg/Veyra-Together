// SPDX-License-Identifier: GPL-3.0-only
package main

import (
	"context"
	"fmt"
	"net"
	"os"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"time"

	"github.com/pion/rtp"
	rtc "github.com/pion/webrtc/v4"
)

func init() {
	ownerVideo = func(ctx context.Context, b *bridge, r vidRequest, in <-chan vidRequest, emit func(any) bool, fail func(string)) {
		// 10.7.1: "Кадр Veyra" comes from the virtual camera, not the window.
		if !r.Render && !ownedWindow(r.HWND) {
			fail("Окно Veyra недоступно: откройте видео в Veyra и не сворачивайте окно.")
			return
		}
		b.serveRTP(ctx, r, in, emit, fail)
	}
}

// veyraWindow is the largest visible Veyra window: the video the owner shows.
func veyraWindow() uintptr {
	enumLock.Lock()
	defer enumLock.Unlock()
	choices = []videoWindow{}
	enumerate.Call(enumCallback, 0)
	var best uintptr
	var area int32
	for _, c := range choices {
		if a := c.Width * c.Height; a > area {
			best, area = c.HWND, a
		}
	}
	return best
}

// ownerAudio captures the Veyra process (the capture card sound it plays),
// encodes it to Opus with ffmpeg and returns it as an RTP track. nil when the
// system cannot capture one application (Windows 10) or anything fails.
func ownerAudio(ctx context.Context) *rtc.TrackLocalStaticRTP {
	apps, err := listApps()
	if err != nil {
		return nil
	}
	token := ""
	self := fmt.Sprint(os.Getpid()) + "-"
	for _, a := range apps {
		if strings.HasPrefix(strings.ToLower(a.Name), "veyra.exe") || strings.HasPrefix(a.ID, self) {
			token = a.ID
			break
		}
	}
	if token == "" {
		h, err := syscall.OpenProcess(0x1000, false, uint32(os.Getpid()))
		if err != nil {
			return nil
		}
		token = processID(h, uint32(os.Getpid()))
		syscall.CloseHandle(h)
	}
	udp, err := net.ListenUDP("udp4", &net.UDPAddr{IP: net.IPv4(127, 0, 0, 1)})
	if err != nil {
		return nil
	}
	port := udp.LocalAddr().(*net.UDPAddr).Port
	cmd := nativeExe(ctx, "ffmpeg", "-hide_banner", "-loglevel", "error", "-f", "s16le", "-ar", "48000", "-ac", "2", "-i", "pipe:0",
		"-c:a", "libopus", "-b:a", "128k", "-application", "lowdelay", "-frame_duration", "10",
		"-f", "rtp", "-payload_type", "111", fmt.Sprintf("rtp://127.0.0.1:%d?pkt_size=1200", port))
	stdin, err := cmd.StdinPipe()
	if err != nil || cmd.Start() != nil {
		udp.Close()
		return nil
	}
	track, err := rtc.NewTrackLocalStaticRTP(rtc.RTPCodecCapability{MimeType: rtc.MimeTypeOpus, ClockRate: 48000, Channels: 2}, "audio", "veyra")
	if err != nil {
		udp.Close()
		stdin.Close()
		return nil
	}
	done := make(chan struct{})
	// 11.4: "Не слышать игру у себя": the tap gives Veyra's sound to the
	// friend and silences the speakers; the process loopback below then
	// hears silence and stays quiet. Without the tap the loopback goes on.
	var wmu sync.Mutex
	var fromTap atomic.Bool
	write := func(pcm []byte, tap bool) error {
		if tap != fromTap.Load() {
			return nil
		}
		wmu.Lock()
		defer wmu.Unlock()
		_, err := stdin.Write(pcm)
		return err
	}
	go func() {
		<-ctx.Done()
		close(done)
		udp.Close()
		wmu.Lock()
		stdin.Close()
		wmu.Unlock()
	}()
	if tapInstall() {
		go func() {
			defer guard("owner-audio-tap")
			defer func() { tapSet(false, false); ownerMute.Store(0) }()
			buf := make([]int16, 2*4800)
			out := make([]byte, 0, 4*4800)
			tick := time.NewTicker(10 * time.Millisecond)
			defer tick.Stop()
			var asked time.Time
			for {
				select {
				case <-done:
					return
				case <-tick.C:
				}
				mute := !ownerHear.Load()
				tapSet(mute, mute)
				if !mute {
					fromTap.Store(false)
					ownerMute.Store(0)
					asked = time.Time{}
					continue
				}
				if asked.IsZero() {
					asked = time.Now()
				}
				age := tapAge()
				live := age >= 0 && age < 300*time.Millisecond
				fromTap.Store(live)
				switch {
				case live:
					ownerMute.Store(1)
				case time.Since(asked) > 2*time.Second:
					ownerMute.Store(2) // Veyra's stream was opened before the hooks: the owner still hears
				}
				n := tapRead(buf)
				if n == 0 || !live {
					continue
				}
				out = out[:0]
				for _, v := range buf[:2*n] {
					out = append(out, byte(v), byte(uint16(v)>>8))
				}
				if write(out, true) != nil {
					return
				}
			}
		}()
	} else if !ownerHear.Load() {
		ownerMute.Store(2)
	}
	go func() {
		defer guard("owner-audio-capture")
		err := captureApp(token, done, func(pcm []byte) error {
			if pcm == nil {
				return nil
			}
			return write(pcm, false)
		})
		if err != nil {
			logEvent("owner: audio capture: %v", err)
		}
	}()
	go func() {
		defer guard("owner-audio-rtp")
		buf := make([]byte, 1500)
		for {
			n, _, err := udp.ReadFrom(buf)
			if err != nil {
				return
			}
			var p rtp.Packet
			if p.Unmarshal(buf[:n]) == nil {
				track.WriteRTP(&p)
			}
		}
	}()
	return track
}
