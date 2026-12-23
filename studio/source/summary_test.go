// SPDX-License-Identifier: GPL-3.0-only
package main

import (
	"testing"
	"time"
)

func TestGameSummary(t *testing.T) {
	now := time.Now()
	play := func(g *gameLog, n int, v string, r *netReport, rtt int) {
		for range n {
			now = now.Add(time.Second)
			g.second(v, r, rtt, 0, 18, 60, now)
		}
	}
	g := &gameLog{}
	play(g, 10, netFine, nil, 20)
	if s := g.summary("owner", "", now); s != nil {
		t.Fatal("ten seconds is not a game", s)
	}
	play(g, 390, netFine, &netReport{Loss: 0.5}, 20)
	s := g.summary("owner", "Петя", now)
	if s == nil || s.Verdict != netFine || s.Side != "fine" || s.Seconds != 400 || s.Ping != 20 || s.Ping95 != 30 || s.FPS != 60 || s.Hurt != 0 || s.Drops != 0 || s.Friend != "Петя" {
		t.Fatalf("%+v", s)
	}
	// a break in the connection, then a bad network for a tenth of the time
	now = now.Add(9 * time.Second)
	play(g, 50, netLossHurts, &netReport{Loss: 6, Broken: 2}, 180)
	s = g.summary("guest", "", now)
	if s.Verdict != netLossHurts || s.Side != "net" || s.Share != 11 || s.Hurt != 50 || s.Drops != 1 || s.Ping95 != 190 || s.Loss < 1 || s.Loss > 1.3 {
		t.Fatalf("%+v", s)
	}
	// the friend's PC most of the time
	play(g, 200, pcFriend, nil, 20)
	if s = g.summary("owner", "", now); s.Verdict != pcFriend || s.Side != "there" {
		t.Fatalf("%+v", s)
	}
	g.reset()
	play(g, 30, netLossHeals, &netReport{Loss: 2}, 40)
	if s = g.summary("guest", "", now); s.Verdict != netLossHeals || s.Side != "fine" || s.Share != 100 {
		t.Fatalf("%+v", s)
	}
	// two reports at once count once
	before := s.Seconds
	g.second(netFine, nil, 40, 0, 18, 60, now)
	if s = g.summary("guest", "", now); s.Seconds != before {
		t.Fatal(s.Seconds)
	}
	// 14.1: the owner's own pauses are no breaks, a restored session is one
	own := &gameLog{own: true}
	play(own, 30, netFine, nil, 20)
	now = now.Add(9 * time.Second)
	play(own, 30, netFine, nil, 20)
	if s := own.summary("owner", "", now); s.Drops != 0 {
		t.Fatal("an encoder restart is not a break", s.Drops)
	}
	own.again()
	own.again()
	play(own, 30, netFine, nil, 20)
	if s := own.summary("owner", "", now); s.Drops != 1 {
		t.Fatal("one break", s.Drops)
	}
}

// The card is there after the session ends, by either side, and gone with the
// next one.
func TestSummaryStates(t *testing.T) {
	now := time.Now()
	g := &nativeGuest{st: guestState{Phase: "playing", Friend: "Миша"}}
	o := &nativeOwner{st: ownerState{Phase: "live", Friend: "Петя"}}
	for i := range 60 {
		at := now.Add(time.Duration(i) * time.Second)
		g.game.second(netFine, nil, 20, 0, 18, 60, at)
		o.game.second(netFine, nil, 20, 0, 18, 60, at)
	}
	g.finish(g.run, "Владелец завершил сеанс.", false)
	o.stop("Сеанс завершён.")
	if g.st.Summary == nil || g.st.Summary.Role != "guest" || g.st.Summary.Friend != "Миша" || o.st.Summary == nil || o.st.Summary.Role != "owner" || o.st.Summary.Friend != "Петя" {
		t.Fatalf("%+v %+v", g.st.Summary, o.st.Summary)
	}
	// ending twice keeps the card
	id := o.st.Summary.ID
	o.stop("Сеанс завершён.")
	if o.st.Summary == nil || o.st.Summary.ID != id {
		t.Fatal("the summary changed")
	}
}
