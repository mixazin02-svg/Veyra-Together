// SPDX-License-Identifier: GPL-3.0-only
package main

// 10.1: latency breakdown for the native RTP player, after Moonlight's
// "host processing latency". The owner stamps the last RTP packet of each
// frame with the time the frame spent on the owner PC (capture or engine frame
// → encoded packet, from the VT8 encoder header), in microseconds. The guest
// reads it, measures how long the frame's packets took to arrive, and shows
// both next to the network RTT and VTPlay's decode/present line. Both ends
// are Pion and negotiate the extension; anything else ignores it.

import (
	"encoding/binary"
	"sync"
	"sync/atomic"

	"github.com/pion/interceptor"
	"github.com/pion/rtp"
	rtc "github.com/pion/webrtc/v4"
)

const hostExtURI = "urn:veyra:together:host-us"

func registerHostExt(me *rtc.MediaEngine) error {
	return me.RegisterHeaderExtension(rtc.RTPHeaderExtensionCapability{URI: hostExtURI}, rtc.RTPCodecTypeVideo)
}

// hostStamper adds the owner time to the marker packet of each frame. set()
// is called right before WriteSample, which packetizes and writes the whole
// frame synchronously.
type hostStamper struct {
	interceptor.NoOp
	us atomic.Uint32
}

func (h *hostStamper) NewInterceptor(string) (interceptor.Interceptor, error) { return h, nil }
func (h *hostStamper) set(us uint32)                                          { h.us.Store(us) }

func (h *hostStamper) BindLocalStream(info *interceptor.StreamInfo, writer interceptor.RTPWriter) interceptor.RTPWriter {
	id := 0
	for _, e := range info.RTPHeaderExtensions {
		if e.URI == hostExtURI {
			id = e.ID
		}
	}
	if id == 0 {
		return writer
	}
	return interceptor.RTPWriterFunc(func(header *rtp.Header, payload []byte, a interceptor.Attributes) (int, error) {
		if us := h.us.Load(); header.Marker && us != 0 {
			var v [4]byte
			binary.BigEndian.PutUint32(v[:], us)
			hdr := header.Clone()
			if hdr.SetExtension(uint8(id), v[:]) == nil {
				return writer.Write(&hdr, payload, a)
			}
		}
		return writer.Write(header, payload, a)
	})
}

// hostExtID returns the negotiated extension ID on a receiver, 0 if none.
func hostExtID(r *rtc.RTPReceiver) uint32 {
	if r == nil {
		return 0
	}
	for _, e := range r.GetParameters().HeaderExtensions {
		if e.URI == hostExtURI {
			return uint32(e.ID)
		}
	}
	return 0
}

// frameTiming collects the guest-side view: owner time per frame and the
// spread between a frame's first and last packet.
type frameTiming struct {
	mu           sync.Mutex
	host, spread window
}

func (t *frameTiming) add(hostUS uint32, spreadMS float64) {
	t.mu.Lock()
	defer t.mu.Unlock()
	if hostUS != 0 {
		t.host.add(float64(hostUS) / 1000)
	}
	t.spread.add(spreadMS)
}

// p50 returns the medians in ms (host 0 when the owner does not stamp).
func (t *frameTiming) p50() (host, spread float64, ok bool) {
	t.mu.Lock()
	defer t.mu.Unlock()
	h, s := t.host.summary(), t.spread.summary()
	host, _ = h["p50"].(float64)
	spread, ok = s["p50"].(float64)
	return
}

func (t *frameTiming) summary() map[string]any {
	t.mu.Lock()
	defer t.mu.Unlock()
	return map[string]any{"ownerMs": t.host.summary(), "arrivalSpreadMs": t.spread.summary()}
}

// hostStamp reads the owner time from a packet, 0 when absent.
func hostStamp(p *rtp.Packet, id uint32) uint32 {
	if id == 0 || !p.Header.Extension {
		return 0
	}
	if v := p.Header.GetExtension(uint8(id)); len(v) == 4 {
		return binary.BigEndian.Uint32(v)
	}
	return 0
}
