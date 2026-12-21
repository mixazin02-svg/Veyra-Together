// SPDX-License-Identifier: GPL-3.0-only
package main

import (
	"context"
	"encoding/json"
	"strings"
	"testing"
	"time"
)

func TestLossMeter(t *testing.T) {
	var m lossMeter
	now := time.Now()
	const rtt = 30 * time.Millisecond
	at := func(d int) time.Time { return now.Add(time.Duration(d) * time.Millisecond) }
	m.add(65530, at(0), rtt, true) // nothing before the first real packet
	for i := range 10 {            // 65530…3, without 65533, 65535 and 1
		if i != 3 && i != 5 && i != 7 {
			m.add(uint16(65530+i), at(i), rtt, false)
		}
	}
	if m.total != 10 || m.lost != 3 {
		t.Fatal("total", m.total, "lost", m.lost)
	}
	m.add(65533, at(9), rtt, false)  // overtaken
	m.add(65535, at(50), rtt, false) // resent
	m.add(1, at(10), rtt, true)      // rebuilt
	m.add(1, at(60), rtt, false)     // and resent after that
	m.add(1, at(61), rtt, false)
	if m.lost != 2 || m.resent != 1 || m.rebuilt != 1 || len(m.missing) != 0 {
		t.Fatalf("%+v", m)
	}
	// a parity that came before its packets
	m.add(5, at(70), rtt, true)
	m.add(4, at(71), rtt, false)
	m.add(5, at(71), rtt, false)
	if m.lost != 2 || m.rebuilt != 1 || m.total != 12 {
		t.Fatalf("%+v", m)
	}
	m.add(30000, at(80), rtt, false) // a new video
	if m.lost != 2 || m.total != 13 {
		t.Fatalf("%+v", m)
	}
}

func TestNetWindow(t *testing.T) {
	var w netWindow
	now := time.Now()
	var r netReport
	for i := range 20 {
		c := netCounts{at: now.Add(time.Duration(i) * time.Second), total: uint64(i * 1000)}
		if i > 10 {
			c.lost, c.rebuilt, c.resent = uint64((i-10)*20), uint64((i-10)*15), uint64((i-10)*5)
		}
		if i >= 12 {
			c.broken = 2
		}
		r = w.add(c)
		if i == 12 && r.Broken != 2 {
			t.Fatal("broken", r)
		}
	}
	if r.Loss != 2 || r.Rebuilt != 15 || r.Resent != 5 || r.Broken != 0 {
		t.Fatalf("%+v", r)
	}
	if r = w.add(netCounts{at: now.Add(21 * time.Second)}); r.Loss != 0 || r.Broken != 0 {
		t.Fatalf("totals went back: %+v", r)
	}
}

func TestVerdicts(t *testing.T) {
	fine := &viewReport{Shown: 60, DecodeMs: 4}
	slow := &viewReport{Shown: 40, DecodeMs: 24}
	for _, c := range []struct {
		n    *netReport
		v    *viewReport
		rtt  int
		fps  float64
		want string
	}{
		{&netReport{}, fine, 20, 60, netFine},
		{nil, nil, 0, 0, netFine},
		{&netReport{Loss: 3}, fine, 20, 60, netLossHeals},
		{&netReport{Loss: 3, Broken: 1}, slow, 20, 60, netLossHurts},
		{&netReport{Loss: 3}, slow, 20, 60, pcDecoder},
		{&netReport{}, fine, 20, 12, pcOwnerFew},
		{&netReport{}, fine, 150, 60, netFar},
		{&netReport{Jitter: 40}, fine, 20, 60, netJitter},
	} {
		if got := guestVerdict(c.n, c.v, c.rtt, c.fps); got != c.want {
			t.Errorf("%+v %+v: %s", c.n, c.v, got)
		}
	}
	live := func() *ownerState { return &ownerState{Auto: true, Target: 20, Limit: 20, RTT: 20} }
	if got := ownerVerdict(nil, fine, live(), 0, 60); got != netFine {
		t.Error(got)
	}
	if got := ownerVerdict(nil, fine, live(), 3, 60); got != netLossHeals {
		t.Error("a friend before 13.3:", got)
	}
	x := live()
	x.Target = 8
	if got := ownerVerdict(&netReport{}, fine, x, 0, 60); got != netNarrow {
		t.Error(got)
	}
	x = live()
	x.QueuePeakMs = 90
	if got := ownerVerdict(&netReport{}, fine, x, 0, 60); got != netUplink {
		t.Error(got)
	}
	if got := ownerVerdict(&netReport{}, slow, live(), 0, 60); got != pcFriend {
		t.Error(got)
	}
	var h verdictHold
	h.take(netFine)
	if h.take(netJitter) != netFine || h.take(netJitter) != netFine || h.take(netJitter) != netJitter || h.take(netLossHurts) != netLossHurts {
		t.Error("flickers or sticks")
	}
}

func TestPeerVersion(t *testing.T) {
	for said, want := range map[string]string{
		"": "old", "12.0.2-alpha.1": "old", togetherVersion: "", "99.0.0-alpha.1": "new", "99.0.0": "new",
		"<b>99.0.0</b>": "old", "99.0.0\n": "old", strings.Repeat("9", 400): "old",
	} {
		v, age := peerVersion(said)
		if age != want || v != "" && v != said || v == "" && peerVersionShape.MatchString(said) {
			t.Errorf("%q: %q %q", said, v, age)
		}
	}
	// the owner hears the friend's version, or its absence, in "caps"
	o := &nativeOwner{}
	s := &ownerSession{o: o, ctx: context.Background()}
	s.receive(map[string]json.RawMessage{"caps": json.RawMessage(`{"input":2,"native":true}`)})
	if o.st.PeerAge != "old" || o.st.Peer != "" {
		t.Errorf("%q %q", o.st.Peer, o.st.PeerAge)
	}
	s.receive(map[string]json.RawMessage{"caps": json.RawMessage(`{"input":2,"native":true,"version":"` + togetherVersion + `"}`)})
	if o.st.PeerAge != "" || o.st.Peer != togetherVersion {
		t.Errorf("%q %q", o.st.Peer, o.st.PeerAge)
	}
	s.receive(map[string]json.RawMessage{"caps": json.RawMessage(`1`)}) // before 10.0
}

// 13.3: with a friend that measures nothing the rate starts low, climbs while
// nothing is lost and falls below what held once the path is full.
func TestFeelOut(t *testing.T) {
	now := time.Now()
	n := &netControl{rate: 20, limit: 20}
	if !n.feelOut() || n.rate != feelStart {
		t.Fatal(n.rate)
	}
	sec := 0
	for ; n.rate < 20 && sec < 60; sec++ {
		now = now.Add(time.Second)
		if s := (netSample{}); n.ready(s, now) {
			n.feedback(s, now)
		}
	}
	if sec > 25 || n.feeling {
		t.Fatal("climbed in", sec, "s to", n.rate, n.feeling)
	}
	n = &netControl{rate: 20, limit: 20}
	n.feelOut()
	for n.rate < 10 {
		now = now.Add(2 * time.Second)
		n.feedback(netSample{}, now)
	}
	held := n.before
	now = now.Add(2 * time.Second)
	if !n.feedback(netSample{loss: 30}, now) || n.rate != held*2/3 || n.feeling {
		t.Fatal(n.rate, held, n.feeling)
	}
	if low := (&netControl{rate: 5, limit: 5}); low.feelOut() {
		t.Fatal("raised a low rate")
	}
}
