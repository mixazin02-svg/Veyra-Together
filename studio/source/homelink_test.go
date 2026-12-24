// SPDX-License-Identifier: GPL-3.0-only
package main

import (
	"context"
	"encoding/json"
	"sync/atomic"
	"testing"
	"time"
)

// 16.2: a PC's own link to its router, and whose network breaks.
func TestHomeLink(t *testing.T) {
	now := time.Now()
	l := &homeLink{}
	ask := func(n int, ms float64) {
		for range n {
			now = now.Add(homeEvery)
			l.add(ms, now)
		}
	}
	ask(40, 2)
	if l.report(now) != nil {
		t.Fatal("no router found")
	}
	l.reset("wifi")
	ask(20, 2)
	if l.report(now) != nil {
		t.Fatal("too early")
	}
	ask(20, 2)
	if r := l.report(now); r == nil || r.Ms != 2 || r.Peak != 2 || r.Lost != 0 || r.Via != "wifi" || r.shaky() {
		t.Fatalf("steady: %+v", r)
	}
	ask(1, 12) // any Wi-Fi
	if l.report(now).shaky() {
		t.Fatal("twelve milliseconds are nothing")
	}
	ask(1, 108)
	if r := l.report(now); !r.shaky() || r.Peak != 108 || r.Ms != 2 {
		t.Fatalf("a late answer: %+v", r)
	}
	ask(26, 2)
	if l.report(now).shaky() {
		t.Fatal("five seconds later it is over")
	}
	ask(2, -1)
	if r := l.report(now); !r.shaky() || r.Lost != 2 {
		t.Fatalf("no answer: %+v", r)
	}
	if l.report(now.Add(10*time.Second)) != nil {
		t.Fatal("an old report")
	}
	far := &homeReport{Via: "wifi", Ms: 15, Peak: 40}
	if far.shaky() {
		t.Fatal("a slow router that is always slow")
	}
	// a router that does not answer at all
	l.reset("cable")
	ask(60, -1)
	if l.report(now) != nil {
		t.Fatal("silence is not a broken network")
	}
	// the span of the usual time is bounded
	l.reset("cable")
	ask(1000, 1)
	if len(l.ms) != homeUsual || len(l.at) != homeUsual {
		t.Fatal(len(l.ms), len(l.at))
	}
}

func TestHomeWatch(t *testing.T) {
	var runs atomic.Int32
	ended := make(chan struct{}, 4)
	h := &homeWatch{run: func(ctx context.Context, l *homeLink) {
		runs.Add(1)
		<-ctx.Done()
		ended <- struct{}{}
	}}
	a, b := h.hold(), h.hold()
	a()
	a() // once
	select {
	case <-ended:
		t.Fatal("still held")
	case <-time.After(50 * time.Millisecond):
	}
	b()
	select {
	case <-ended:
	case <-time.After(5 * time.Second):
		t.Fatal("runs on")
	}
	h.hold()()
	<-ended
	if runs.Load() != 2 {
		t.Fatal(runs.Load())
	}
}

func TestNetPlace(t *testing.T) {
	ok := &homeReport{Via: "wifi", Ms: 2, Peak: 5}
	wifi := &homeReport{Via: "wifi", Ms: 2, Peak: 90}
	cable := &homeReport{Via: "cable", Ms: 1, Peak: 1, Lost: 1}
	for _, c := range []struct {
		mine, theirs *homeReport
		want         string
	}{
		{wifi, ok, netHereWifi}, {cable, nil, netHereCable}, {ok, wifi, netThereWifi}, {nil, cable, netThereCable},
		{ok, ok, netBeyond}, {ok, nil, netLossHurts}, {nil, nil, netLossHurts}, {wifi, wifi, netHereWifi},
	} {
		if got := placed(netLossHurts, c.mine, c.theirs); got != c.want {
			t.Errorf("%v, %v: %s", c.mine, c.theirs, got)
		}
	}
	if placed(pcDecoder, wifi, ok) != pcDecoder || placed(netFine, wifi, ok) != netFine {
		t.Error("only a network in trouble has a place")
	}
	// the other PC's word comes up to a second later
	h := &verdictHold{}
	h.take(netFine)
	if h.take(netBeyond) != netLossHurts || h.take(netThereWifi) != netThereWifi {
		t.Error("a guess on the screen")
	}
	h = &verdictHold{}
	h.take(netFine)
	h.take(netBeyond)
	h.take(netBeyond)
	if h.take(netBeyond) != netBeyond {
		t.Error("never says it")
	}
}

// The stalls of a game: where, and at which second of the minute.
func TestStallLog(t *testing.T) {
	ok := &homeReport{Via: "wifi", Ms: 2, Peak: 5}
	bad := &homeReport{Via: "wifi", Ms: 2, Peak: 120}
	minute := time.Date(2026, 1, 1, 20, 0, 0, 0, time.Local)
	verdict := map[bool]string{false: netFine, true: netLossHurts}
	play := func(g *gameLog, stalls []int, mine, theirs *homeReport) {
		at := map[int]bool{}
		last := 0
		for _, s := range stalls {
			for i := range 4 {
				at[s+i] = true
			}
			last = max(last, s)
		}
		for s := range last + 30 {
			r, m, h := &netReport{Loss: 0.2}, ok, ok
			if at[s] {
				r, m, h = &netReport{Loss: 5, Broken: 1, Jitter: 90}, mine, theirs
			}
			g.second(g.placed(verdict[at[s]], m, h), r, 50, 0, 10, 30, minute.Add(time.Duration(s)*time.Second))
		}
	}
	// two real PCs: a second of each minute, now and then another one
	var real []int
	for i, s := range []int{3, 32, 0, 3, 3, 10, 3, 57, 2, 2, 51, 2, 0, 0, 1, 1, 2, 59, 1} {
		real = append(real, 60*(i+1)+s)
	}
	g := &gameLog{}
	play(g, real, ok, bad)
	s := g.summary("guest", "", time.Now())
	if s.Verdict != netThereWifi || s.Side != "there" || s.Place != "" || s.Beat != netBeat || g.stalls.n < 15 {
		t.Fatalf("%q %q %d", s.Place, s.Beat, g.stalls.n)
	}
	// anywhere in the minute, both routers steady
	g.reset()
	play(g, []int{65, 142, 201, 288, 330, 419, 497, 560, 611, 698}, ok, ok)
	if s = g.summary("guest", "", time.Now()); s.Verdict != netBeyond || s.Side != "net" || s.Beat != "" {
		t.Fatalf("%q %q", s.Place, s.Beat)
	}
	// two stalls say nothing, and without the other PC's word there is no place
	g.reset()
	play(g, []int{65, 142}, bad, ok)
	if s = g.summary("guest", "", time.Now()); s.Verdict != netLossHurts || s.Place != "" {
		t.Fatal(s.Verdict, s.Place)
	}
	g.reset()
	play(g, []int{65, 142, 201, 288}, nil, nil)
	if s = g.summary("guest", "", time.Now()); s.Verdict != netLossHurts || s.Place != "" {
		t.Fatal(s.Verdict, s.Place)
	}
	// a router that answers late all the time has no part in the stalls
	g.reset()
	ok = bad
	play(g, []int{65, 142, 201, 288, 330}, bad, &homeReport{Via: "cable", Ms: 1, Peak: 80})
	if s = g.summary("guest", "", time.Now()); s.Verdict != netLossHurts {
		t.Fatal(s.Verdict)
	}
	if g.reset(); g.stalls.n != 0 || g.stalls.places != nil {
		t.Fatal("the next game starts with the last one's stalls")
	}
}

// Each PC hears about the other's router; an older Together sends nothing.
func TestHomeExchange(t *testing.T) {
	msg := func(v any) (m map[string]json.RawMessage) {
		b, _ := json.Marshal(v)
		json.Unmarshal(b, &m)
		return m
	}
	o := &nativeOwner{run: 1}
	s := &ownerSession{o: o, run: 1, open: true}
	d := deviceReport{Net: &netReport{}, Home: &homeReport{Via: "wifi", Ms: 2, Peak: 90}}
	s.receive(msg(map[string]any{"device12": d}))
	if h := o.st.GuestHome; !h.shaky() || h.Via != "wifi" {
		t.Fatalf("%+v", h)
	}
	d.Home = nil
	s.receive(msg(map[string]any{"device12": d}))
	if o.st.GuestHome != nil {
		t.Fatal("kept an old word")
	}
	if knowsHome("16.1.0-alpha.1") || knowsHome("") || !knowsHome("16.2.0-alpha.1") || !knowsHome("17.0.0") {
		t.Fatal("versions")
	}
	g := &nativeGuest{run: 1}
	gs := &guestSession{g: g, run: 1}
	gs.receive(msg(map[string]any{"home": homeReport{Via: "cable", Ms: 1, Peak: 1, Lost: 2}}))
	if h := g.st.OwnerHome; !h.shaky() || h.Via != "cable" {
		t.Fatalf("%+v", h)
	}
	gs.receive(msg(map[string]any{"home": homeReport{}}))
	if g.st.OwnerHome != nil {
		t.Fatal("the owner does not know, and neither do we")
	}
}
