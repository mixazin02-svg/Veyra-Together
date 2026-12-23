// SPDX-License-Identifier: GPL-3.0-only
package main

import (
	"context"
	"encoding/json"
	"strings"
	"testing"
	"time"
)

// two friends with 14.1, each with the other in the list
func pairHubs(t *testing.T) (a, b *callHub, fa, fb *testFriends, key string) {
	key = randomHex(32)
	fa = &testFriends{me: "Миша", code: "AAAAAAAA", list: []friendEntry{{ID: "petya", Name: "Петя", Key: key}}}
	fb = &testFriends{me: "Петя", code: "BBBBBBBB", list: []friendEntry{{ID: "misha", Name: "Миша", Key: key}, {ID: "nobody", Name: "Никто", Key: randomHex(32)}}}
	a, b = testHub(fa), testHub(fb)
	a.start()
	b.start()
	t.Cleanup(func() { a.stop(); b.stop() })
	return
}

func (h *callHub) sees(id string) string { return h.board.here()[id] }

// Friends see each other and each other's calls without PeerJS.
func TestPairCalls(t *testing.T) {
	br := newTestBroker(t)
	useBrokers(t, "tcp://"+br.l.Addr().String())
	takeNotes()
	a, b, fa, _, key := pairHubs(t)
	waitFor(t, "both are here", 8*time.Second, func() bool { return a.sees("petya") == "here" && b.sees("misha") == "here" })
	if b.sees("nobody") != "" || len(b.testCalls()) != 0 {
		t.Fatal("nobody calls", b.testCalls())
	}
	start := time.Now()
	unset := a.board.set(key, "host")
	waitFor(t, "the call", 2*time.Second, func() bool { return b.testCalls()["misha"] == "host" })
	t.Logf("the call took %v", time.Since(start).Round(time.Millisecond))
	if n := takeNotes(); len(n) != 1 || n[0].body != "«Миша» зовёт поиграть." {
		t.Fatal("one notification", n)
	}
	list, _, code := b.friendsFn()
	v := b.view(list, code)
	if h := v["here"].(map[string]string); h["misha"] != "host" || v["status"].(map[string]string)["misha"] != "host" {
		t.Fatal(v)
	}
	unset()
	waitFor(t, "the call ends", 2*time.Second, func() bool { return len(b.testCalls()) == 0 && b.sees("misha") == "here" })
	// The same friend calls again: news again. This time it only wants to play.
	a.want(key)
	waitFor(t, "a want", 3*time.Second, func() bool { return b.testCalls()["misha"] == "want" })
	if n := takeNotes(); len(n) != 1 || n[0].body != "«Миша» ждёт, когда вы покажете игру." {
		t.Fatal(n)
	}
	a.unwant(key)
	waitFor(t, "the want ends", 2*time.Second, func() bool { return len(b.testCalls()) == 0 })
	// They play; a call from someone who plays is not shown to him.
	fa.mu.Lock()
	fa.busy = true
	fa.mu.Unlock()
	waitFor(t, "plays", 2*time.Second, func() bool { return b.sees("misha") == "play" })
	b.board.set(key, "host")
	time.Sleep(600 * time.Millisecond)
	if len(a.testCalls()) != 0 {
		t.Fatal("a call during a game", a.testCalls())
	}
	// Together closes: gone at once. Without a goodbye: after a while.
	a.stop()
	waitFor(t, "goodbye", 2*time.Second, func() bool { return b.sees("misha") == "" })
	b.board.mu.Lock()
	p := b.board.pairs[key]
	p.theirs, p.seen = "here", time.Now().Add(-pairStale-time.Second)
	b.board.mu.Unlock()
	if b.sees("misha") != "" {
		t.Fatal("seen long ago")
	}
	br.mu.Lock()
	defer br.mu.Unlock()
	for _, s := range br.seen {
		if strings.Contains(s, key) || strings.Contains(s, `"st"`) {
			t.Fatal("the server can read it")
		}
	}
}

// A copy of somebody's word sent again later changes nothing.
func TestPairReplay(t *testing.T) {
	h := testHub(&testFriends{})
	b := h.board
	key := randomHex(32)
	b.mu.Lock()
	b.join(h, friendEntry{ID: "misha", Name: "Миша", Key: key})
	p := b.pairs[key]
	b.mu.Unlock()
	word := func(inst string, n uint64, st string) []byte {
		raw, _ := json.Marshal(pairWord{Inst: inst, N: n, St: st})
		return p.topic.seal(raw)
	}
	call := word("x", 5, "host")
	b.heard(h, p, call, "mqtt")
	if h.testCalls()["misha"] != "host" {
		t.Fatal("no call")
	}
	b.heard(h, p, word("x", 6, "here"), "mqtt")
	b.heard(h, p, call, "mqtt")
	if len(h.testCalls()) != 0 || h.sees("misha") != "here" {
		t.Fatal("the old call counts again")
	}
	b.heard(h, p, word(b.inst, 9, "host"), "mqtt") // our own word comes back
	b.heard(h, p, topicOf("other").seal([]byte(`{"i":"y","n":1,"st":"host"}`)), "mqtt")
	if len(h.testCalls()) != 0 {
		t.Fatal("not a friend's word")
	}
}

// Without any server a call goes through the DHT.
func TestPairDHT(t *testing.T) {
	newDHTNet(t, 80, 10, 10)
	useBrokers(t)
	useDHT(t)
	a, b, _, _, key := pairHubs(t)
	waitFor(t, "in the DHT", 10*time.Second, func() bool { return openDHT().up() })
	unset := a.board.set(key, "host")
	look := func() {
		b.board.mu.Lock()
		if p := b.board.pairs[key]; p != nil {
			p.look = time.Now()
		}
		b.board.mu.Unlock()
	}
	written := func(st string) func() bool {
		return func() bool {
			a.board.mu.Lock()
			defer a.board.mu.Unlock()
			p := a.board.pairs[key]
			return p != nil && p.note == st
		}
	}
	waitFor(t, "the note", 10*time.Second, written("host"))
	look()
	waitFor(t, "the call", 6*time.Second, func() bool { return b.testCalls()["misha"] == "host" })
	unset()
	waitFor(t, "the note is taken back", 10*time.Second, written("here"))
	look()
	waitFor(t, "the call ends", 6*time.Second, func() bool { return len(b.testCalls()) == 0 })
}

// A friend is added by code, and both keep the same key, without PeerJS.
func TestPairFriendCode(t *testing.T) {
	br := newTestBroker(t)
	useBrokers(t, "tcp://"+br.l.Addr().String())
	fa, fb := &testFriends{me: "Миша", code: "K7QM4XHT"}, &testFriends{me: "Петя", code: "BBBBBBBB"}
	a, b := testHub(fa), testHub(fb)
	a.start()
	defer a.stop()
	defer b.stop()
	waitFor(t, "inbox", 6*time.Second, func() bool { a.mu.Lock(); defer a.mu.Unlock(); return a.inbox })
	b.request("k7qm 4xht") // his Together has just opened
	waitFor(t, "the request", 8*time.Second, func() bool { a.mu.Lock(); defer a.mu.Unlock(); return len(a.requests) == 1 })
	a.mu.Lock()
	r := a.requests[0]
	a.mu.Unlock()
	if r.Name != "Петя" {
		t.Fatal(r)
	}
	a.answer(r.Conn, true)
	waitFor(t, "both are friends", 5*time.Second, func() bool {
		la, _, _ := a.friendsFn()
		lb, _, _ := b.friendsFn()
		return len(la) == 1 && len(lb) == 1 && la[0].Key == lb[0].Key && lb[0].Name == "Миша"
	})
	// They see each other at once.
	waitFor(t, "presence", 8*time.Second, func() bool { return len(a.board.here()) == 1 && len(b.board.here()) == 1 })
}

// testOwner and testGuest run real sessions up to the check number.
func testOwner(t *testing.T, cfg ownerConfig) (*nativeOwner, chan func(*ownerSession), chan *ownerConfig, context.CancelFunc) {
	o := &nativeOwner{run: 1}
	ctx, cancel := context.WithCancel(context.Background())
	cmds, end := make(chan func(*ownerSession), 4), make(chan *ownerConfig, 1)
	o.cmds = cmds
	go func() { end <- o.session(ctx, 1, cfg, cmds) }()
	t.Cleanup(func() {
		cancel()
		select {
		case <-end:
		case <-time.After(3 * time.Second):
		}
	})
	return o, cmds, end, cancel
}

func testGuest(t *testing.T, cfg guestConfig) (*nativeGuest, chan *guestConfig, context.CancelFunc) {
	g := &nativeGuest{run: 1, slot: -1, asks: make(chan string, 4), audioUp: make(chan struct{}, 1), copied: make(chan struct{}, 1), st: guestState{Phase: "connecting"}}
	ctx, cancel := context.WithCancel(context.Background())
	end := make(chan *guestConfig, 1)
	go func() { end <- g.session(ctx, 1, cfg) }()
	t.Cleanup(func() {
		cancel()
		select {
		case <-end:
		case <-time.After(3 * time.Second):
		}
	})
	return g, end, cancel
}

func sessionTest(t *testing.T) {
	fastLoopback = true
	old := current
	if old == nil {
		current = &bridge{}
	}
	t.Cleanup(func() { fastLoopback = false; current = old })
}

func (o *nativeOwner) now() ownerState { o.mu.Lock(); defer o.mu.Unlock(); return o.st }
func (g *nativeGuest) now() guestState { g.mu.Lock(); defer g.mu.Unlock(); return g.st }

// Six digits are enough, and they are there before the big invitation is.
func TestMeetSessionCode(t *testing.T) {
	sessionTest(t)
	br := newTestBroker(t)
	useBrokers(t, "tcp://"+br.l.Addr().String())
	o, _, _, _ := testOwner(t, ownerConfig{Code: "482716", Invite: true, Height: 720, FPS: 60, Rate: 10})
	waitFor(t, "the code", 8*time.Second, func() bool { return o.now().Code == "482716" })
	if st := o.now(); st.Phase != "invite" || st.Ways != "test1" || !strings.Contains(st.Text, "код") {
		t.Fatalf("%+v", st)
	}
	// A guest whose try does not get through (his answer is lost) tries again.
	first := meetTest(t, "vcg10-"+randomUUID())
	pc, err := guestPC(guestConfig{Code: "482716"})
	if err != nil {
		t.Fatal(err)
	}
	defer pc.Close()
	pc.CreateDataChannel("vc10", nil)
	offer, err := pc.CreateOffer(nil)
	if err != nil {
		t.Fatal(err)
	}
	payload, _ := json.Marshal(pjOffer{SDP: pjSDP{Type: "offer", SDP: offer.SDP}, Type: "data", ConnectionID: "dc_first", Label: "vc10"})
	first.send(peerMsg{Type: "OFFER", Payload: payload, Dst: "vc10-482716"})
	if m := hearTest(t, first, 6*time.Second); m.Type != "ANSWER" && m.Type != "CANDIDATE" {
		t.Fatal(m)
	}
	g, _, _ := testGuest(t, guestConfig{Code: "482716"})
	waitFor(t, "the same number on both", 15*time.Second, func() bool {
		return o.now().Check != "" && o.now().Check == g.now().Check
	})
}

// No server answers: the big invitation is there, with no code in it, and the
// two PCs still find each other again after a break (the friend has 14.1).
func TestMeetSessionInvitation(t *testing.T) {
	sessionTest(t)
	useBrokers(t)
	o, cmds, _, _ := testOwner(t, ownerConfig{Code: "482716", Invite: true, Height: 720, FPS: 60, Rate: 10})
	waitFor(t, "the invitation", 20*time.Second, func() bool { return o.now().Invite != "" })
	st := o.now()
	if st.Code != "" || !strings.HasPrefix(st.Invite, "VT4.0.VC3.") || !strings.Contains(st.Text, "большое приглашение") {
		t.Fatalf("%+v", st)
	}
	code, vc3, err := parseInvitation(st.Invite)
	if err != nil || code != "" {
		t.Fatal(code, err)
	}
	g, _, _ := testGuest(t, guestConfig{Invite: vc3, Direct: true})
	waitFor(t, "the reply", 15*time.Second, func() bool { return g.now().Reply != "" })
	g.copied <- struct{}{}
	reply := g.now().Reply
	cmds <- func(s *ownerSession) { s.reply(reply) }
	waitFor(t, "the same number on both", 20*time.Second, func() bool {
		return o.now().Check != "" && o.now().Check == g.now().Check
	})
	type both struct{ own, peer string }
	got := make(chan both, 1)
	cmds <- func(s *ownerSession) {
		s.ready, s.secret, s.peerMeets = true, "abcd", true
		n := s.lost("x")
		s.ready = false
		if n == nil {
			got <- both{}
			return
		}
		gs := &guestSession{g: g, run: 1, cfg: guestConfig{Invite: vc3, Direct: true}, ready: true, secret: "abcd", peerMeets: true}
		m := gs.lost("x")
		if m == nil {
			got <- both{n.Code, ""}
			return
		}
		got <- both{n.Code, m.Code}
	}
	if r := <-got; r.own == "" || r.own != r.peer {
		t.Fatal("they do not meet again", r)
	}
}
