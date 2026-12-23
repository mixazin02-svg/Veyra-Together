// SPDX-License-Identifier: GPL-3.0-only
package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func bellHome(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_CACHE_HOME", home)
	t.Setenv("LOCALAPPDATA", home)
}

// 14.2: the friend closed Veyra, the bell near the clock listens for him.
func TestBellCalls(t *testing.T) {
	bellHome(t)
	br := newTestBroker(t)
	useBrokers(t, "tcp://"+br.l.Addr().String())
	takeNotes()
	key := randomHex(32)
	fa := &testFriends{me: "Миша", code: "AAAAAAAA", list: []friendEntry{{ID: "petya", Name: "Петя", Key: key}}}
	fb := &testFriends{me: "Петя", code: "BBBBBBBB", list: []friendEntry{{ID: "misha", Name: "Миша", Key: key}}}
	a := testHub(fa)
	a.start()
	defer a.stop()
	b := &bell{make: func() *callHub { h := testHub(fb); h.board.resting = "bell"; return h }}
	b.keep(true, false)
	defer b.keep(false, false)
	waitFor(t, "the bell is seen", 8*time.Second, func() bool { return a.sees("petya") == "bell" })
	if len(a.testCalls()) != 0 || !a.board.met(key) {
		t.Fatal("a bell is no call, but the friend is reached without PeerJS")
	}
	unset := a.board.set(key, "host")
	defer unset()
	var note desktopNote
	waitFor(t, "the notification", 3*time.Second, func() bool {
		n := takeNotes()
		if len(n) == 1 {
			note = n[0]
		}
		return len(n) == 1
	})
	if note.kind != "host" || note.friend != "misha" || note.body != "«Миша» зовёт поиграть." {
		t.Fatal(note)
	}
	time.Sleep(1200 * time.Millisecond)
	if n := takeNotes(); len(n) != 0 {
		t.Fatal("one call, one notification", n)
	}

	b.save()
	dir, _ := togetherDir()
	if log, err := os.ReadFile(filepath.Join(dir, bellLogName)); err != nil || !strings.Contains(string(log), "test1: up true") || !strings.Contains(string(log), "bell: listens") || strings.Contains(string(log), key) {
		t.Fatal("the log for the report", string(log), err)
	}

	// The click: Veyra opens and knows what for, once.
	b.last = note
	b.errand()
	var e bellErrand
	json.Unmarshal(bellCommand([]byte(`{"op":"bell-go"}`)), &e)
	if e.Kind != "host" || e.Friend != "misha" {
		t.Fatal(e)
	}
	json.Unmarshal(bellCommand([]byte(`{"op":"bell-go"}`)), &e)
	if e.Kind != "" {
		t.Fatal("the errand is done", e)
	}
	bellFile("bell-go.json", bellErrand{"misha", "host", time.Now().Add(-time.Hour)}, true)
	json.Unmarshal(bellCommand([]byte(`{"op":"bell-go"}`)), &e)
	if e.Kind != "" {
		t.Fatal("an old click means nothing", e)
	}

	// Veyra is open now: the bell is silent and says no goodbye.
	unset()
	waitFor(t, "still there", 2*time.Second, func() bool { return a.sees("petya") == "bell" })
	b.keep(false, true)
	veyra := testHub(fb)
	veyra.start()
	seen := map[string]bool{}
	waitFor(t, "Veyra answers", 8*time.Second, func() bool { s := a.sees("petya"); seen[s] = true; return s == "here" })
	if seen[""] {
		t.Fatal("he looked away for a moment")
	}
	// And back: Veyra closes with a goodbye, the bell takes over.
	veyra.stop()
	b.keep(true, false)
	waitFor(t, "the bell again", 8*time.Second, func() bool { return a.sees("petya") == "bell" })
	b.keep(false, false) // «Не беспокоить», or closed
	waitFor(t, "goodbye", 3*time.Second, func() bool { return a.sees("petya") == "" })
}

// Two programs of one person do not take each other for the friend.
func TestBellOwnWords(t *testing.T) {
	bellHome(t)
	br := newTestBroker(t)
	useBrokers(t, "tcp://"+br.l.Addr().String())
	key := randomHex(32)
	fr := &testFriends{me: "Петя", code: "BBBBBBBB", list: []friendEntry{{ID: "misha", Name: "Миша", Key: key}}}
	a, b := testHub(fr), testHub(fr)
	b.board.resting = "bell"
	a.start()
	b.start()
	defer a.stop()
	defer b.stop()
	b.board.set(key, "host")
	waitFor(t, "both speak", 8*time.Second, func() bool {
		br.mu.Lock()
		defer br.mu.Unlock()
		n := 0
		for _, s := range br.seen {
			if strings.HasPrefix(s, pairTopic(key).name) {
				n++
			}
		}
		return n >= 2
	})
	time.Sleep(300 * time.Millisecond)
	if a.sees("misha") != "" || b.sees("misha") != "" || len(a.testCalls()) != 0 {
		t.Fatal("its own words", a.board.here(), b.board.here())
	}
}

// A friend request that came to the bell is answered in Veyra.
func TestBellRequests(t *testing.T) {
	bellHome(t)
	h := testHub(&testFriends{me: "Петя", code: "BBBBBBBB"})
	pub := strings.Repeat("ab", 32)
	h.requests = []friendRequest{{Conn: "req-1", Src: "x", Name: "Миша", Pub: pub, At: time.Now()}, {Conn: "req-2", Src: "y", Name: "Поздно", Pub: pub, At: time.Now().Add(-time.Hour)}}
	b := &bell{hub: h}
	b.keep(false, true)
	v := testHub(&testFriends{me: "Петя", code: "BBBBBBBB"})
	v.afterBell()
	if len(v.requests) != 1 || v.requests[0].Name != "Миша" || v.requests[0].Conn != "req-1" || v.alertSeq != 1 {
		t.Fatal(v.requests)
	}
	v.requests = nil
	v.afterBell()
	if len(v.requests) != 0 {
		t.Fatal("taken twice")
	}
}

func TestBellChoice(t *testing.T) {
	bellHome(t)
	state := func(cmd string) (st struct {
		Can, Auto, Up bool
		Mode          string
	}) {
		json.Unmarshal(guest.command([]byte(cmd)), &st)
		return
	}
	if st := state(`{"op":"bell"}`); st.Mode != "" || st.Up || st.Auto {
		t.Fatal("off until asked", st)
	}
	if st := state(`{"op":"bell-set","mode":"on"}`); st.Mode != "on" || readBell().Mode != "on" {
		t.Fatal(st)
	}
	dir, _ := togetherDir()
	whole, _ := os.ReadFile(filepath.Join(dir, "bell.json"))
	os.WriteFile(filepath.Join(dir, "bell.json"), whole[:4], 0600)
	if bellMode("quiet") != "quiet" {
		t.Fatal("half a file is no answer")
	}
	os.WriteFile(filepath.Join(dir, "bell.json"), whole, 0600)
	if bellMode("quiet") != "on" {
		t.Fatal("read again")
	}
	if st := state(`{"op":"bell-set","mode":"loud"}`); st.Mode != "on" {
		t.Fatal(st)
	}
	if st := state(`{"op":"bell-set","mode":"off"}`); st.Mode != "off" || bellWanted(st.Mode) {
		t.Fatal(st)
	}
	for _, c := range []struct {
		mode      string
		veyra, en bool
		want      string
	}{{"on", false, false, "Veyra Together: ждём звонка"}, {"quiet", false, true, "Veyra Together: do not disturb"}, {"on", true, false, "Veyra Together открыта"}} {
		if got := bellTip(c.mode, c.veyra, c.en); got != c.want {
			t.Error(got)
		}
	}
}

// The bell reads the list, never writes it, and keeps it when it cannot be read.
func TestBellFriends(t *testing.T) {
	bellHome(t)
	get := bellFriends()
	if list, _, code := get(); code != "" || len(list) != 0 {
		t.Fatal(list, code)
	}
	dir, _ := friendsDir()
	path := filepath.Join(dir, "friends-v10.json")
	if _, err := os.Stat(path); err == nil {
		t.Fatal("it wrote a list")
	}
	b := &bell{make: func() *callHub { h := newCallHub(); h.friendsFn = get; return h }}
	if b.keep(true, false) || b.hub != nil {
		t.Fatal("nobody to listen to")
	}
	if err := saveFriends(friendFile{Me: "Петя", Code: "BBBBBBBB", Friends: []friendEntry{{ID: "misha", Name: "Миша", Key: randomHex(32)}}}); err != nil {
		t.Fatal(err)
	}
	if list, me, code := get(); len(list) != 1 || me != "Петя" || code != "BBBBBBBB" {
		t.Fatal(list, me, code)
	}
	os.WriteFile(path, []byte("{"), 0600)
	os.Chtimes(path, time.Now(), time.Now().Add(time.Minute))
	if list, _, code := get(); len(list) != 1 || code != "BBBBBBBB" {
		t.Fatal("half a file is not an empty list", list, code)
	}
	os.Remove(path)
	if list, _, code := get(); len(list) != 1 || code != "BBBBBBBB" {
		t.Fatal("gone for a moment", list, code)
	}
	saveFriends(friendFile{Me: "Петя", Code: "BBBBBBBB"})
	os.Chtimes(path, time.Now(), time.Now().Add(2*time.Minute))
	if list, _, _ := get(); len(list) != 0 {
		t.Fatal("removed in Veyra", list)
	}
}
