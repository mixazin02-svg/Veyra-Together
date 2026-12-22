// SPDX-License-Identifier: GPL-3.0-only
package main

import (
	"bytes"
	"context"
	"sync"
	"testing"
	"time"

	"github.com/pion/interceptor"
	"github.com/pion/rtp"
	rtc "github.com/pion/webrtc/v4"
	"github.com/pion/webrtc/v4/pkg/media"
)

func TestFECRebuildsOnePacket(t *testing.T) {
	enc := newFECEncoder()
	var parities [][]byte
	send := func(b []byte) { parities = append(parities, append([]byte(nil), b...)) }
	enc.send.Store(&send)
	var sent []*rtp.Packet
	for i := 0; i < 30; i++ {
		seq := uint16(65530 + i) // crosses the wrap
		payload := bytes.Repeat([]byte{byte(i + 1)}, 100+i*7)
		p := &rtp.Packet{Header: rtp.Header{Version: 2, PayloadType: 105, SSRC: 7, SequenceNumber: seq, Timestamp: uint32(i / 10 * 1500), Marker: i%10 == 9}, Payload: payload}
		sent = append(sent, p)
		enc.add(seq, p.Timestamp, p.Marker, payload)
	}
	if len(parities) != 3 { // a group ends with each frame (10 packets < 12)
		t.Fatalf("parities %d", len(parities))
	}
	dec := newFECDecoder()
	lost := map[int]bool{3: true, 15: true, 16: true, 29: true}
	var got []*rtp.Packet
	for i, p := range sent {
		if !lost[i] {
			got = append(got, dec.media(p)...)
		}
	}
	for _, m := range parities {
		got = append(got, dec.parity(m)...)
	}
	// Group 2 lost two packets: no rebuild from parity alone.
	if len(got) != 2 {
		t.Fatalf("rebuilt %d", len(got))
	}
	for _, r := range got {
		i := int(r.SequenceNumber - 65530)
		w := sent[i]
		if !bytes.Equal(r.Payload, w.Payload) || r.Timestamp != w.Timestamp || r.Marker != w.Marker || r.PayloadType != 105 || r.SSRC != 7 {
			t.Fatalf("packet %d rebuilt wrong", i)
		}
	}
	// A NACK retransmission of 15 arrives: 16 can now be rebuilt from the pending parity.
	more := dec.media(sent[15])
	if len(more) != 1 || more[0].SequenceNumber != sent[16].SequenceNumber || !bytes.Equal(more[0].Payload, sent[16].Payload) {
		t.Fatalf("pending group: %v", more)
	}
	if dec.recovered.Load() != 3 {
		t.Fatalf("recovered %d", dec.recovered.Load())
	}
	// Garbage is ignored.
	if dec.parity([]byte{fecMagic, 200, 0, 0}) != nil || dec.parity([]byte{1, 2}) != nil {
		t.Fatal("garbage parsed")
	}
	enc.adapt(10, false)
	if enc.group.Load() != fecGroupMin {
		t.Fatal("adapt")
	}
}

// dropSeqs loses chosen video packets on the owner's wire, retransmissions
// included, so only FEC can bring them back.
type dropSeqs struct {
	interceptor.NoOp
	mu   sync.Mutex
	drop func(seq uint16) bool
}

func (d *dropSeqs) NewInterceptor(string) (interceptor.Interceptor, error) { return d, nil }
func (d *dropSeqs) BindLocalStream(_ *interceptor.StreamInfo, w interceptor.RTPWriter) interceptor.RTPWriter {
	return interceptor.RTPWriterFunc(func(h *rtp.Header, p []byte, a interceptor.Attributes) (int, error) {
		if d.drop(h.SequenceNumber) {
			return len(p), nil
		}
		return w.Write(h, p, a)
	})
}

func TestRTPGuestFECLoopback(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	me := &rtc.MediaEngine{}
	if err := me.RegisterCodec(rtc.RTPCodecParameters{RTPCodecCapability: h264Capability(), PayloadType: 105}, rtc.RTPCodecTypeVideo); err != nil {
		t.Fatal(err)
	}
	var first uint16
	var started bool
	var mu sync.Mutex
	dropper := &dropSeqs{drop: func(seq uint16) bool {
		mu.Lock()
		defer mu.Unlock()
		if !started {
			first, started = seq, true
		}
		n := seq - first
		return n > 20 && n%9 == 4 // after the first IDR, one packet in nine
	}}
	ir := &interceptor.Registry{}
	ir.Add(dropper) // innermost: also drops NACK retransmissions
	if err := rtc.ConfigureNack(me, ir); err != nil {
		t.Fatal(err)
	}
	enc := newFECEncoder()
	ir.Add(enc)
	se := rtc.SettingEngine{}
	se.SetIncludeLoopbackCandidate(true)
	owner, err := rtc.NewAPI(rtc.WithMediaEngine(me), rtc.WithInterceptorRegistry(ir), rtc.WithSettingEngine(se)).NewPeerConnection(rtc.Configuration{})
	if err != nil {
		t.Fatal(err)
	}
	defer owner.Close()
	track, _ := rtc.NewTrackLocalStaticSample(h264Capability(), "render", "veyra")
	if _, err := owner.AddTransceiverFromTrack(track, rtc.RTPTransceiverInit{Direction: rtc.RTPTransceiverDirectionSendonly}); err != nil {
		t.Fatal(err)
	}
	odc, err := fecChannel(owner)
	if err != nil {
		t.Fatal(err)
	}
	opened := make(chan struct{})
	odc.OnOpen(func() {
		send := func(b []byte) { odc.Send(b) }
		enc.send.Store(&send)
		close(opened)
	})

	guest, err := rtpGuestWithConfig(true, false, mediaConfig(true, nil))
	if err != nil {
		t.Fatal(err)
	}
	defer guest.Close()
	offer, err := videoDescription(ctx, owner, true)
	if err != nil {
		t.Fatal(err)
	}
	dec := newFECDecoder()
	gdc, err := fecChannel(guest)
	if err != nil {
		t.Fatal(err)
	}
	gdc.OnMessage(func(m rtc.DataChannelMessage) { dec.push(dec.parity(m.Data)) })
	if err := applyRTPOffer(guest, offer); err != nil {
		t.Fatal("offer with the FEC channel rejected: ", err)
	}
	out := &lockedBuffer{}
	stats := &rtpStats{}
	done := make(chan error, 1)
	guest.OnTrack(func(tr *rtc.TrackRemote, rr *rtc.RTPReceiver) {
		done <- pumpRTP(ctx, tr, out, func() { sendPLI(guest, tr) }, stats, dec)
	})
	answer, err := videoDescription(ctx, guest, false)
	if err != nil {
		t.Fatal(err)
	}
	if err := owner.SetRemoteDescription(rtc.SessionDescription{Type: rtc.SDPTypeAnswer, SDP: answer}); err != nil {
		t.Fatal(err)
	}
	select {
	case <-opened:
	case <-ctx.Done():
		t.Fatal("FEC channel did not open")
	}
	big := make([]byte, 9000)
	for i := range big {
		big[i] = byte(i%250 + 1)
	}
	idr := append([]byte{0, 0, 0, 1, 0x67, 0x42, 0, 0x1f, 0, 0, 0, 1, 0x68, 0xce, 0, 0, 0, 1, 0x65}, big...)
	units := [][]byte{idr}
	for i := 0; i < 40; i++ {
		p := make([]byte, 3500)
		for j := range p {
			p[j] = byte((i+j)%250 + 1)
		}
		units = append(units, append([]byte{0, 0, 0, 1, 0x41}, p...))
	}
	for _, u := range append([][]byte{idr}, units...) {
		if err := track.WriteSample(media.Sample{Data: u, Duration: time.Second / 60}); err != nil {
			t.Fatal(err)
		}
		time.Sleep(4 * time.Millisecond)
	}
	for stats.frames.Load() < uint64(len(units)) {
		select {
		case <-ctx.Done():
			t.Fatalf("frames %d of %d, skipped %d, rebuilt %d, parity %d/%d", stats.frames.Load(), len(units), stats.skipped.Load(), dec.recovered.Load(), dec.parities.Load(), enc.sent.Load())
		case err := <-done:
			t.Fatalf("pump ended: %v", err)
		case <-time.After(20 * time.Millisecond):
		}
	}
	if stats.skipped.Load() != 0 || dec.recovered.Load() < 10 {
		t.Fatalf("skipped %d, rebuilt %d", stats.skipped.Load(), dec.recovered.Load())
	}
	t.Logf("frames %d, rebuilt %d packets from %d parity messages", stats.frames.Load(), dec.recovered.Load(), dec.parities.Load())
}

// 13.2: with loss, a packet left alone at the end of a frame gets parity too.
func TestFECGroupOfOne(t *testing.T) {
	enc, dec := newFECEncoder(), newFECDecoder()
	var parity [][]byte
	send := func(b []byte) { parity = append(parity, append([]byte(nil), b...)) }
	enc.send.Store(&send)
	enc.add(1, 100, true, []byte("alone"))
	if len(parity) != 0 {
		t.Fatal("parity for a single packet without loss")
	}
	enc.adapt(10, false)
	enc.add(2, 200, true, []byte("alone too"))
	if len(parity) != 1 {
		t.Fatal("no parity for the lone packet")
	}
	dec.media(&rtp.Packet{Header: rtp.Header{SequenceNumber: 1, PayloadType: 105, SSRC: 7}, Payload: []byte("alone")})
	got := dec.parity(parity[0])
	if len(got) != 1 || string(got[0].Payload) != "alone too" || got[0].SequenceNumber != 2 || !got[0].Marker {
		t.Fatal("rebuilt", got)
	}
}
