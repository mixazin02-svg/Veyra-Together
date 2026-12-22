// SPDX-License-Identifier: GPL-3.0-only
package main

import (
	"context"
	"fmt"
	"net"
	"os"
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
	// The Qt process owns the audio. Never select an unrelated Veyra launcher.
	token := ownAudioToken()
	if token == "" {
		return nil
	}
	meter, _ := ctx.Value(meterKey{}).(*soundMeter)
	if meter == nil {
		meter = &soundMeter{}
	}
	udp, err := net.ListenUDP("udp4", &net.UDPAddr{IP: net.IPv4(127, 0, 0, 1)})
	if err != nil {
		return nil
	}
	port := udp.LocalAddr().(*net.UDPAddr).Port
	track, err := rtc.NewTrackLocalStaticRTP(rtc.RTPCodecCapability{MimeType: rtc.MimeTypeOpus, ClockRate: 48000, Channels: 2}, "audio", "veyra")
	if err != nil {
		udp.Close()
		return nil
	}
	done := make(chan struct{})
	// 11.4: "Не слышать игру у себя": the tap gives Veyra's sound to the
	// friend and silences the speakers; the process loopback below then
	// hears silence and stays quiet. Without the tap the loopback goes on.
	var fromTap atomic.Bool
	// Retain a very short queue and just one RTP track across device or encoder restarts.
	chunks := make(chan []byte, 6)
	write := func(pcm []byte, tap bool) error {
		if tap != fromTap.Load() || len(pcm) == 0 {
			return nil
		}
		meter.sample(pcm, time.Now())
		select {
		case chunks <- append([]byte(nil), pcm...):
		default:
		}
		return nil
	}
	go func() { <-ctx.Done(); close(done); udp.Close() }()
	go func() {
		defer guard("owner-opus")
		for ctx.Err() == nil {
			func() {
				procCtx, stop := context.WithCancel(ctx)
				defer stop()
				cmd := nativeExe(procCtx, "ffmpeg", opusArgs(fmt.Sprintf("rtp://127.0.0.1:%d?pkt_size=1200", port))...)
				stdin, e := cmd.StdinPipe()
				if e != nil {
					return
				}
				defer stdin.Close()
				if cmd.Start() != nil {
					return
				}
				exited := make(chan struct{})
				go func() { cmd.Wait(); close(exited) }()
				if _, e = stdin.Write(pcmHeader()); e != nil {
					return
				}
				for {
					select {
					case <-done:
						return
					case <-exited:
						return
					case pcm := <-chunks:
						if _, e = stdin.Write(pcm); e != nil {
							return
						}
					}
				}
			}()
			if ctx.Err() != nil {
				return
			}
			meter.attempts.Add(1)
			select {
			case <-done:
				return
			case <-time.After(time.Second):
			}
			for len(chunks) > 0 {
				<-chunks
			}
		}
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
		for ctx.Err() == nil {
			err := captureApp(token, done, func(pcm []byte) error { return write(pcm, false) })
			if ctx.Err() != nil {
				return
			}
			if err != nil {
				logEvent("owner: audio capture: %v", err)
			}
			meter.attempts.Add(1)
			select {
			case <-done:
				return
			case <-time.After(2 * time.Second):
			}
		}
	}()
	go func() {
		defer guard("owner-audio-rtp")
		var seq uint16
		var stamp uint32
		copies, _ := ctx.Value(soundCopyKey{}).(*soundCopies)
		if copies == nil {
			copies = &soundCopies{}
		}
		out := soundSender{copies: copies, write: track.WriteRTP}
		buf := make([]byte, 1500)
		for {
			n, _, err := udp.ReadFrom(buf)
			if err != nil {
				return
			}
			var p rtp.Packet
			if p.Unmarshal(buf[:n]) == nil {
				// 10 ms Opus at 48 kHz. Keep the sequence continuous across FFmpeg restarts.
				seq++
				stamp += 480
				p.SequenceNumber = seq
				p.Timestamp = stamp
				out.send(p.Clone())
			}
		}
	}()
	return track
}

func init() {
	ownAudioToken = func() string {
		h, err := syscall.OpenProcess(0x1000, false, uint32(os.Getpid()))
		if err != nil {
			return ""
		}
		defer syscall.CloseHandle(h)
		return processID(h, uint32(os.Getpid()))
	}
}
