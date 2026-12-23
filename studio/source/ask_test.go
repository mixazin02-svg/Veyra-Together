// SPDX-License-Identifier: GPL-3.0-only
package main

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	"github.com/gorilla/websocket"
)

// askOwner is a running owner's session; with a console, its gamepad is ready.
func askOwner(t *testing.T, console bool) (*nativeOwner, *ownerSession) {
	t.Helper()
	old := current
	b := &bridge{}
	if console {
		b.oberon = &oberonLink{conn: &websocket.Conn{}, lastPoll: time.Now().Add(time.Hour)}
		b.pad = &oberonPad{b.oberon}
	}
	current = b
	ctx, cancel := context.WithCancel(context.Background())
	o := &nativeOwner{run: 1}
	s := &ownerSession{o: o, run: 1, ctx: ctx, ready: true, cfg: ownerConfig{Friend: "Миша"}}
	t.Cleanup(func() {
		for _, f := range s.cleanup {
			f()
		}
		cancel()
		current = old
	})
	return o, s
}

func ownerGets(s *ownerSession, msg string) {
	m := map[string]json.RawMessage{}
	json.Unmarshal([]byte(msg), &m)
	s.receive(m)
}

// 14.2: the friend asks for control and the owner answers.
func TestAskOwner(t *testing.T) {
	takeNotes()
	o, s := askOwner(t, false)
	ownerGets(s, `{"ask":"control"}`)
	if !o.st.Ask || o.st.Armed {
		t.Fatalf("the question is not shown: %+v", o.st)
	}
	if n := takeNotes(); len(n) != 1 || n[0].body != "«Миша» просит геймпад. Отдать: Ctrl+Alt+F11." {
		t.Fatal("no notification while Veyra is behind", n)
	}
	ownerGets(s, `{"ask":"control"}`)
	if n := takeNotes(); len(n) != 0 {
		t.Fatal("one question, one notification", n)
	}
	s.askAnswer(true) // the console is not connected: the question stays, with the reason
	if !o.st.Ask || o.st.AskError == "" || s.armed {
		t.Fatalf("yes without a console: %+v", o.st)
	}
	s.askAnswer(false)
	if o.st.Ask || o.st.AskError != "" {
		t.Fatalf("no: %+v", o.st)
	}
	ownerGets(s, `{"ask":"control"}`)
	if o.st.Ask || len(takeNotes()) != 0 {
		t.Fatal("after a no the next question waits")
	}
	s.askNext = time.Time{}
	ownerGets(s, `{"ask":"control"}`)
	s.askTick(time.Now().Add(askLife + time.Second))
	if o.st.Ask {
		t.Fatal("a question nobody answers is over")
	}
	ownerGets(s, `{"ask":"control"}`)
	ownerGets(s, `{"ask":"cancel"}`)
	if o.st.Ask {
		t.Fatal("the friend took it back")
	}
	ownerGets(s, `{"ask":["control"]}`)
	ownerGets(s, `{"ask":"everything"}`)
	if o.st.Ask {
		t.Fatal("unknown words")
	}
	s.ready = false
	ownerGets(s, `{"ask":"control"}`)
	if o.st.Ask {
		t.Fatal("before the check number is confirmed nobody asks")
	}
}

func TestAskHandOver(t *testing.T) {
	takeNotes()
	inFront = true
	defer func() { inFront = false }()
	o, s := askOwner(t, true)
	b := current
	ownerGets(s, `{"ask":"control"}`)
	if len(takeNotes()) != 0 {
		t.Fatal("Veyra is in front: its own window asks")
	}
	s.askAnswer(true)
	if !s.armed || !b.armed || !o.st.Armed || o.st.Ask || !s.askedAt.IsZero() {
		t.Fatalf("yes: %+v", o.st)
	}
	ownerGets(s, `{"ask":"control"}`)
	if o.st.Ask {
		t.Fatal("the friend has it already")
	}
	ownerGets(s, `{"ask":"back"}`)
	if s.armed || b.armed || o.st.Armed || o.st.Text != "Друг вернул управление." {
		t.Fatalf("back: %+v", o.st)
	}
	s.askAnswer(true)
	if s.armed {
		t.Fatal("an answer without a question hands nothing over")
	}
}

func TestAskKeys(t *testing.T) {
	old := hostNative
	defer func() { hostNative = old }()
	o, s := askOwner(t, true)
	b := current
	o.cmds = make(chan func(*ownerSession), 8)
	hostNative = o
	run := func() int {
		n := len(o.cmds)
		for range n {
			(<-o.cmds)(s)
		}
		return n
	}
	var k handKeys
	k.poll(true, false)
	k.poll(true, false) // held
	if run() != 1 || !s.armed || b.background {
		t.Fatal("Ctrl+Alt+F11 hands over once; Veyra is in front")
	}
	k.poll(false, false)
	k.poll(true, false)
	if run() != 1 || s.armed {
		t.Fatal("and takes back")
	}
	focus = false
	defer func() { focus = true }()
	k.poll(false, false)
	k.poll(true, false)
	if run(); !s.armed || !b.background {
		t.Fatal("from another window the friend may play at once")
	}
	s.arm(false)
	k.poll(false, true)
	if run() != 1 || s.armed {
		t.Fatal("F4 without a question does nothing")
	}
	ownerGets(s, `{"ask":"control"}`)
	k.poll(false, false)
	k.poll(false, true)
	if run(); !s.armed {
		t.Fatal("F4 answers yes")
	}
}

// 14.2: the friend's side.
func TestAskGuest(t *testing.T) {
	g := &nativeGuest{run: 1, asks: make(chan string, 4)}
	s := &guestSession{g: g, run: 1, ready: true}
	get := func(msg string) {
		m := map[string]json.RawMessage{}
		json.Unmarshal([]byte(msg), &m)
		s.receive(m)
	}
	s.askFor("control")
	if g.st.Ask != "" {
		t.Fatal("an older Together does not know the question")
	}
	s.peerAsks = true
	s.askFor("control")
	if g.st.Ask != "wait" {
		t.Fatalf("%+v", g.st)
	}
	get(`{"asked":"no"}`)
	if g.st.Ask != "no" {
		t.Fatalf("%+v", g.st)
	}
	s.askTick(time.Now().Add(askShown + time.Second))
	if g.st.Ask != "" {
		t.Fatal("the answer goes off the screen")
	}
	s.askFor("control")
	if g.st.Ask != "" {
		t.Fatal("not again right after a no")
	}
	s.askNext = time.Time{}
	s.askFor("control")
	s.askFor("cancel")
	if g.st.Ask != "" {
		t.Fatal("cancel")
	}
	s.askFor("control")
	s.askTick(time.Now().Add(2 * askLife))
	if g.st.Ask != "late" {
		t.Fatal("an owner who does not answer")
	}
	s.askFor("control")
	get(`{"armed":true}`)
	if !s.armed || !g.st.Armed || g.st.Ask != "" {
		t.Fatalf("yes: %+v", g.st)
	}
	get(`{"asked":"no"}`)
	if g.st.Ask != "" {
		t.Fatal("a late no means nothing")
	}
	s.askFor("back")
	if s.armed || g.st.Armed || g.st.Text != "Вы отдали управление." {
		t.Fatalf("back: %+v", g.st)
	}
	for v, want := range map[string]bool{"": false, "14.1.0-alpha.1": false, "14.2.0-alpha.1": true, "14.2.0": true, "15.0.0": true} {
		if knowsAsk(v) != want {
			t.Error(v, !want)
		}
	}
}
