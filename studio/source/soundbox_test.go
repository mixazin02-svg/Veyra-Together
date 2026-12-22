// SPDX-License-Identifier: GPL-3.0-only
package main

import (
	"context"
	"encoding/binary"
	"fmt"
	"io"
	"math"
	"math/rand/v2"
	"net"
	"os/exec"
	"slices"
	"sync"
	"testing"
	"time"

	"github.com/pion/rtp"
	rtc "github.com/pion/webrtc/v4"
	"github.com/pion/webrtc/v4/pkg/media/oggreader"
)

// tonePackets are real Opus packets of a steady tone, made as the owner makes
// them.
var tonePackets = sync.OnceValues(func() ([][]byte, error) {
	cmd := exec.Command(soundTestTool("ffmpeg"), "-hide_banner", "-loglevel", "error", "-f", "lavfi", "-i", "sine=frequency=440:sample_rate=48000:duration=12",
		"-ac", "2", "-c:a", "libopus", "-b:a", "128k", "-application", "lowdelay", "-frame_duration", "10", "-page_duration", "10000", "-f", "ogg", "pipe:1")
	out, err := cmd.StdoutPipe()
	if err != nil {
		return nil, err
	}
	if err := cmd.Start(); err != nil {
		return nil, err
	}
	r, _, err := oggreader.NewWith(out)
	if err != nil {
		return nil, err
	}
	var all [][]byte
	for n := 0; ; n++ {
		p, _, err := r.ParseNextPage()
		if err != nil {
			break
		}
		if n > 0 {
			all = append(all, p)
		}
	}
	io.Copy(io.Discard, out)
	return all, cmd.Wait()
})

func tone(t *testing.T) [][]byte {
	t.Helper()
	p, err := tonePackets()
	if err != nil || len(p) < 1000 {
		t.Skipf("no ffmpeg with libopus: %d packets, %v", len(p), err)
	}
	return p
}

type soundRun struct {
	loss     float64
	burst    int           // packets of the path lost in a row
	jitter   time.Duration // extra delay, up to
	stallAt  time.Duration // the path holds everything back for `stall`
	stall    time.Duration
	copies   int32
	drift    float64       // the owner's clock against the speakers', 0.001 = 0.1% fast
	len      time.Duration // 0: 11 s
	measured time.Duration // from when the wait is measured
}

type soundResult struct {
	delay  float64 // ms from the owner's packet to the speakers, the average of the last second
	worst  float64 // the largest of the measured part
	silent int     // ms of silence after the start
	clicks int     // jumps in the tone
	n      soundCounts
}

func (r soundResult) String() string {
	return fmt.Sprintf("задержка %3.0f мс (до %3.0f), тишины %3d мс, щелчков %d, потеряно %d, спасено %d, дорисовано %d, выброшено %d", r.delay, r.worst, r.silent, r.clicks, r.n.lost, r.n.saved, r.n.made, r.n.dropped)
}

// runSound plays a session in virtual time.
func runSound(t *testing.T, o soundRun) soundResult {
	packets := tone(t)
	if o.len == 0 {
		o.len = 11 * time.Second
	}
	if o.burst == 0 {
		o.burst = 1
	}
	rnd := rand.New(rand.NewPCG(7, 11))
	type wire struct {
		at time.Duration
		p  *rtp.Packet
	}
	var path []wire
	copies := &soundCopies{}
	copies.n.Store(o.copies)
	var now time.Duration
	left := 0
	out := soundSender{copies: copies, write: func(p *rtp.Packet) error {
		if left > 0 {
			left--
			return nil
		}
		if rnd.Float64() < o.loss/float64(o.burst) {
			left = o.burst - 1
			return nil
		}
		at := now + 20*time.Millisecond
		if o.jitter > 0 {
			at += time.Duration(rnd.Int64N(int64(o.jitter)))
		}
		if o.stall > 0 && now >= o.stallAt && now < o.stallAt+o.stall {
			at = max(at, o.stallAt+o.stall+20*time.Millisecond)
		}
		path = append(path, wire{at, p})
		return nil
	}}
	step := time.Duration(float64(10*time.Millisecond) / (1 + o.drift))
	sent := map[uint16]time.Duration{}
	for i := 0; now < o.len; i++ {
		out.send(&rtp.Packet{Header: rtp.Header{SequenceNumber: uint16(65000 + i), Timestamp: uint32(i * 480)}, Payload: packets[i%len(packets)]})
		sent[uint16(65000+i)] = now
		now += step
	}
	slices.SortStableFunc(path, func(a, b wire) int { return int(a.at - b.at) })

	box := newSoundBox()
	start := time.Now()
	var r soundResult
	var heard []float32
	var delays []float64
	buf := make([]float32, 960)
	i := 0
	for clock := time.Duration(0); clock < o.len; clock += 10 * time.Millisecond {
		for ; i < len(path) && path[i].at <= clock; i++ {
			box.push(path[i].p.SequenceNumber, path[i].p.Payload, start.Add(path[i].at))
		}
		box.pull(buf, 1)
		heard = append(heard, buf...)
		if clock >= max(o.measured, 500*time.Millisecond) && box.on && !box.fill {
			// what plays now left the owner when the packet at the head did
			head := sent[uint16(box.next-1)]
			delays = append(delays, float64(clock-head)/1e6+float64(len(box.pcm)/2)/48)
		}
	}
	for k := range delays {
		r.worst = max(r.worst, delays[k])
	}
	last := delays[len(delays)-min(100, len(delays)):]
	for _, d := range last {
		r.delay += d / float64(len(last))
	}
	// A 440 Hz tone never changes faster than its slope: a larger step is a click.
	top := float32(0)
	for _, v := range heard {
		top = max(top, v)
	}
	limit := top * float32(2*math.Pi*440/48000) * 2.5
	begin := 0
	for begin < len(heard)-2 && heard[begin] == 0 {
		begin += 2
	}
	quiet := 0
	for k := begin + 960; k+2 < len(heard); k += 2 {
		if d := heard[k+2] - heard[k]; d > limit || d < -limit {
			r.clicks++
		}
		if heard[k] == 0 && heard[k+2] == 0 {
			quiet++
		}
	}
	r.silent = quiet / 48
	r.n, _, _ = box.read()
	return r
}

func TestSoundBox(t *testing.T) {
	for _, c := range []struct {
		name  string
		o     soundRun
		delay float64 // ms, the most allowed at the end (20 of them are the path)
		quiet int     // ms of silence allowed
		made  uint64  // packets made up, the most
	}{
		{"clean", soundRun{}, 60, 0, 0},
		{"stall 1 s", soundRun{stallAt: 4 * time.Second, stall: time.Second}, 90, 1000, 10},
		{"stall 200 ms", soundRun{stallAt: 4 * time.Second, stall: 200 * time.Millisecond}, 90, 200, 10},
		{"jitter 40 ms", soundRun{jitter: 40 * time.Millisecond}, 110, 0, 10},
		{"loss 3%, old", soundRun{loss: 0.03}, 90, 0, 60},
		{"loss 3%", soundRun{loss: 0.03, copies: 1}, 90, 0, 6},
		{"loss 6%, bursts of 2", soundRun{loss: 0.06, burst: 2, copies: 2}, 90, 0, 20},
		{"owner's clock fast", soundRun{drift: 0.002}, 70, 0, 0},
		{"owner's clock slow", soundRun{drift: -0.002}, 70, 0, 0},
	} {
		t.Run(c.name, func(t *testing.T) {
			r := runSound(t, c.o)
			t.Log(r)
			if r.delay > c.delay || r.silent > c.quiet || r.n.made > c.made {
				t.Errorf("limits: delay %.0f ms, silence %d ms, made up %d", c.delay, c.quiet, c.made)
			}
			if r.clicks > 4 {
				t.Errorf("%d clicks", r.clicks)
			}
		})
	}
}

// The volume moves without a step, muted sound is silence and is not counted.
func TestSoundBoxVolume(t *testing.T) {
	packets := tone(t)
	box := newSoundBox()
	now := time.Now()
	buf := make([]float32, 960)
	peak := func(from, to int, vol soundLevel) float32 {
		top := float32(0)
		for i := from; i < to; i++ {
			box.push(uint16(i), packets[i], now.Add(time.Duration(i)*10*time.Millisecond))
			box.pull(buf, vol)
			top = 0
			for _, v := range buf {
				top = max(top, v)
			}
		}
		return top
	}
	full := peak(0, 60, 1)
	half := peak(60, 80, 0.5)
	if math.Abs(float64(half/full)-0.5) > 0.05 {
		t.Fatalf("volume: %v against %v", half, full)
	}
	peak(80, 82, 0)
	_, _, before := box.read()
	if v := peak(82, 100, 0); v != 0 {
		t.Fatalf("muted: %v", v)
	}
	if _, _, after := box.read(); after != before {
		t.Fatal("muted packets count as played")
	}
	// a jump of the numbers starts anew
	box.push(30000, packets[0], now.Add(2*time.Second))
	if box.level() != 480 || !box.fill {
		t.Fatalf("restart: level %d", box.level())
	}
	box.push(30001, nil, now)
	box.push(30001, []byte{3}, now)
}

// The owner's ffmpeg gives a packet for every 10 ms at once.
func TestOwnerOpusSteady(t *testing.T) {
	conn, err := net.ListenUDP("udp4", &net.UDPAddr{IP: net.IPv4(127, 0, 0, 1)})
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	cmd := exec.CommandContext(ctx, soundTestTool("ffmpeg"), opusArgs(fmt.Sprintf("rtp://127.0.0.1:%d?pkt_size=1200", conn.LocalAddr().(*net.UDPAddr).Port))...)
	in, err := cmd.StdinPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err := cmd.Start(); err != nil {
		t.Skip(err)
	}
	const n = 350
	var mu sync.Mutex
	var got []time.Time
	go func() {
		buf := make([]byte, 1500)
		for {
			k, _, err := conn.ReadFrom(buf)
			if err != nil {
				return
			}
			var p rtp.Packet
			if p.Unmarshal(buf[:k]) == nil && opusSamples(p.Payload) == 480 {
				mu.Lock()
				got = append(got, time.Now())
				mu.Unlock()
			}
		}
	}()
	in.Write(pcmHeader())
	block := make([]byte, 1920)
	for i := range 960 {
		binary.LittleEndian.PutUint16(block[2*i:], uint16(int16(8000*math.Sin(float64(i)/20))))
	}
	tick := time.NewTicker(10 * time.Millisecond)
	defer tick.Stop()
	for range n {
		<-tick.C
		if _, err := in.Write(block); err != nil {
			t.Fatal(err)
		}
	}
	time.Sleep(200 * time.Millisecond)
	mu.Lock()
	defer mu.Unlock()
	if len(got) < n-100 {
		t.Fatalf("%d packets of %d", len(got), n)
	}
	tail := got[len(got)-200:]
	bunched := 0
	for i := 1; i < len(tail); i++ {
		if tail[i].Sub(tail[i-1]) < 2*time.Millisecond {
			bunched++
		}
	}
	t.Logf("%d packets, %d of the last 200 right behind another", len(got), bunched)
	if bunched > 60 { // before 13.4: three of every four
		t.Fatalf("the packets leave in bunches: %d of 200", bunched)
	}
}

// Over a real connection: every tenth packet is lost on its way, the second
// copy passes SRTP and takes its place, and the speakers get the tone.
func TestGuestSpeaker(t *testing.T) {
	packets := tone(t)
	ctx, cancel := context.WithTimeout(t.Context(), 20*time.Second)
	defer cancel()
	fastLoopback = true
	defer func() { fastLoopback = false }()
	var mu sync.Mutex
	var heard []float32
	saved := runSpeaker
	runSpeaker = func(ctx context.Context, opened func(), fill func([]float32)) error {
		opened()
		tick := time.NewTicker(10 * time.Millisecond)
		defer tick.Stop()
		buf := make([]float32, 960)
		for {
			select {
			case <-ctx.Done():
				return ctx.Err()
			case <-tick.C:
				fill(buf)
				mu.Lock()
				heard = append(heard, buf...)
				mu.Unlock()
			}
		}
	}
	defer func() { runSpeaker = saved }()

	owner, err := ownerPC(ownerConfig{Route: "lan"})
	if err != nil {
		t.Fatal(err)
	}
	defer owner.Close()
	track, err := rtc.NewTrackLocalStaticRTP(rtc.RTPCodecCapability{MimeType: rtc.MimeTypeOpus, ClockRate: 48000, Channels: 2}, "audio", "veyra")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := owner.AddTransceiverFromTrack(track, rtc.RTPTransceiverInit{Direction: rtc.RTPTransceiverDirectionSendonly}); err != nil {
		t.Fatal(err)
	}
	pc, err := guestPC(guestConfig{Route: "lan"})
	if err != nil {
		t.Fatal(err)
	}
	defer pc.Close()
	g := &nativeGuest{slot: -1, audioUp: make(chan struct{}, 1)}
	g.volume.Store(100)
	s := &guestSession{g: g, ctx: ctx, pc: pc}
	pc.OnTrack(func(tr *rtc.TrackRemote, _ *rtc.RTPReceiver) { go s.playAudio(ctx, tr) })
	offer, err := videoDescription(ctx, owner, true)
	if err != nil {
		t.Fatal(err)
	}
	if err := pc.SetRemoteDescription(rtc.SessionDescription{Type: rtc.SDPTypeOffer, SDP: offer}); err != nil {
		t.Fatal(err)
	}
	answer, err := videoDescription(ctx, pc, false)
	if err != nil {
		t.Fatal(err)
	}
	if err := owner.SetRemoteDescription(rtc.SessionDescription{Type: rtc.SDPTypeAnswer, SDP: answer}); err != nil {
		t.Fatal(err)
	}
	copies := &soundCopies{}
	copies.follow(true, 0)
	first := map[uint16]bool{}
	out := soundSender{copies: copies, write: func(p *rtp.Packet) error {
		if n := p.SequenceNumber; n%10 == 0 && !first[n] {
			first[n] = true
			return nil
		}
		return track.WriteRTP(p)
	}}
	tick := time.NewTicker(10 * time.Millisecond)
	defer tick.Stop()
	for i := range 400 {
		<-tick.C
		out.send(&rtp.Packet{Header: rtp.Header{Version: 2, SequenceNumber: uint16(i + 1), Timestamp: uint32(i * 480)}, Payload: packets[i]})
	}
	r := s.soundNow(time.Now())
	c, wait, played := s.box.Load().read()
	t.Logf("%+v, played %d, wait %d ms, report %+v", c, played, wait, r)
	if c.packets < 300 || c.saved < 20 || c.lost > 4 || played < 250 {
		t.Fatal("the second copies did not help")
	}
	if wait > 90 || r.Device != "own" {
		t.Fatalf("wait %d ms", wait)
	}
	mu.Lock()
	defer mu.Unlock()
	loud := 0
	for _, v := range heard {
		if v > 0.05 || v < -0.05 {
			loud++
		}
	}
	if loud < len(heard)/3 {
		t.Fatalf("%d of %d samples are loud", loud, len(heard))
	}
}
