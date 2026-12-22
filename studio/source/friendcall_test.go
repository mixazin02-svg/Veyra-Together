// SPDX-License-Identifier: GPL-3.0-only
package main

import (
	"context"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/gorilla/websocket"
)

// fakePeerJS relays by id like the PeerJS server: OPEN or ID-TAKEN on
// connect, a message to an id that is not there comes back as EXPIRE.
func fakePeerJS(t *testing.T) {
	var mu sync.Mutex
	clients := map[string]*websocket.Conn{}
	locks := map[string]*sync.Mutex{}
	write := func(id string, m peerMsg) {
		mu.Lock()
		c, l := clients[id], locks[id]
		mu.Unlock()
		if c != nil {
			l.Lock()
			c.WriteJSON(m)
			l.Unlock()
		}
	}
	up := websocket.Upgrader{CheckOrigin: func(*http.Request) bool { return true }}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		id := r.URL.Query().Get("id")
		c, err := up.Upgrade(w, r, nil)
		if err != nil {
			return
		}
		defer c.Close()
		mu.Lock()
		if clients[id] != nil {
			mu.Unlock()
			c.WriteJSON(peerMsg{Type: "ID-TAKEN"})
			return
		}
		clients[id], locks[id] = c, &sync.Mutex{}
		mu.Unlock()
		defer func() {
			mu.Lock()
			if clients[id] == c {
				delete(clients, id)
			}
			mu.Unlock()
		}()
		write(id, peerMsg{Type: "OPEN"})
		for {
			var m peerMsg
			if c.ReadJSON(&m) != nil {
				return
			}
			if m.Type == "HEARTBEAT" || m.Dst == "" {
				continue
			}
			m.Src = id
			mu.Lock()
			there := clients[m.Dst] != nil
			mu.Unlock()
			if there {
				write(m.Dst, m)
			} else {
				dst := m.Dst
				time.AfterFunc(150*time.Millisecond, func() { write(id, peerMsg{Type: "EXPIRE", Src: dst, Dst: id}) })
			}
		}
	}))
	t.Cleanup(srv.Close)
	t.Setenv("VT_PEERJS", "ws://"+strings.TrimPrefix(srv.URL, "http://")+"/")
}

type testFriends struct {
	mu   sync.Mutex
	list []friendEntry
	me   string
	code string
	busy bool
}

func testHub(f *testFriends) *callHub {
	h := newCallHub()
	h.friendsFn = func() ([]friendEntry, string, string) {
		f.mu.Lock()
		defer f.mu.Unlock()
		return append([]friendEntry(nil), f.list...), f.me, f.code
	}
	h.addFn = func(key, name string) error {
		f.mu.Lock()
		defer f.mu.Unlock()
		f.list = append(f.list, friendEntry{ID: randomHex(6), Name: name, Key: key})
		return nil
	}
	h.busyFn = func() bool { f.mu.Lock(); defer f.mu.Unlock(); return f.busy }
	return h
}

func waitFor(t *testing.T, what string, d time.Duration, ok func() bool) {
	t.Helper()
	end := time.Now().Add(d)
	for !ok() {
		if time.Now().After(end) {
			t.Fatal("timed out:", what)
		}
		time.Sleep(20 * time.Millisecond)
	}
}

func (h *callHub) testCalls() map[string]string {
	h.mu.Lock()
	defer h.mu.Unlock()
	out := map[string]string{}
	for id, c := range h.calls {
		if time.Since(c.Seen) <= callFresh {
			out[id] = c.Kind
		}
	}
	return out
}

// takeNotes returns and forgets the notifications shown so far (notify_other.go).
func takeNotes() []desktopNote {
	notesMu.Lock()
	defer notesMu.Unlock()
	n := notesShown
	notesShown = nil
	return n
}

// 11.3: «Позвать» and «Подключиться» reach the friend without a message.
func TestFriendCallKnock(t *testing.T) {
	fakePeerJS(t)
	takeNotes()
	knockEvery, callFresh = 150*time.Millisecond, 600*time.Millisecond
	t.Cleanup(func() { knockEvery, callFresh = 5*time.Second, 13*time.Second })
	key := randomHex(32)
	b := &testFriends{me: "Петя", code: "BBBBBBBB", list: []friendEntry{{ID: "misha", Name: "Миша", Key: key}, {ID: "blocked", Name: "Блок", Key: randomHex(32), Blocked: true}}}
	hb := testHub(b)
	hb.start()
	defer hb.stop()
	waitFor(t, "inbox online", 3*time.Second, func() bool { hb.mu.Lock(); defer hb.mu.Unlock(); return hb.online && hb.inbox })
	if len(hb.testCalls()) != 0 {
		t.Fatal("nobody calls yet")
	}
	// Миша presses «Позвать»: his room answers the knock.
	ctx, cancel := context.WithCancel(context.Background())
	room, err := dialMeeting(ctx, "vc10-"+friendRoom(key))
	if err != nil {
		t.Fatal(err)
	}
	go func() {
		for m := range room.in {
			if isKnock(m) {
				answerKnock(room, m)
			}
		}
	}()
	waitFor(t, "a host call", 3*time.Second, func() bool { return hb.testCalls()["misha"] == "host" })
	if n := takeNotes(); len(n) != 1 || n[0].body != "«Миша» зовёт поиграть." {
		t.Fatal("11.7: one Windows notification for the call", n)
	}
	v := hb.view(b.list, b.code)
	if c := v["calls"].([]callView); len(c) != 1 || c[0].Name != "Миша" || c[0].Kind != "host" || v["alert"].(int) != 1 {
		t.Fatal(v)
	}
	hb.hide("misha")
	if c := hb.view(b.list, b.code)["calls"].([]callView); len(c) != 0 {
		t.Fatal("«Позже» hides the call", c)
	}
	if st := hb.view(b.list, b.code)["status"].(map[string]string); st["misha"] != "host" {
		t.Fatal("the row still shows it", st)
	}
	// The room closes: the call is over.
	room.close()
	cancel()
	waitFor(t, "the call ends", 3*time.Second, func() bool { return len(hb.testCalls()) == 0 })
	// Миша presses «Подключиться» while nobody shares: "хочет поиграть".
	ha := testHub(&testFriends{me: "Миша", code: "AAAAAAAA"})
	ha.want(key)
	waitFor(t, "a want call", 3*time.Second, func() bool { return hb.testCalls()["misha"] == "want" })
	if n := takeNotes(); len(n) != 1 || n[0].body != "«Миша» ждёт, когда вы покажете игру." {
		t.Fatal("11.7: the want has its own text", n)
	}
	ha.unwant(key)
	waitFor(t, "the want ends", 3*time.Second, func() bool { return len(hb.testCalls()) == 0 })
	// During a session nobody is knocked.
	ha.want(key)
	b.mu.Lock()
	b.busy = true
	b.mu.Unlock()
	time.Sleep(4 * knockEvery)
	if c := hb.testCalls(); len(c) != 0 {
		t.Fatal("busy: no calls", c)
	}
	ha.unwantAll()
}

// 11.3: a friend added by code, without a session; both keep the same key.
func TestFriendCode(t *testing.T) {
	fakePeerJS(t)
	a := &testFriends{me: "Миша", code: "K7QM4XHT"}
	b := &testFriends{me: "Петя", code: "BBBBBBBB"}
	ha, hb := testHub(a), testHub(b)
	ha.start()
	hb.start()
	defer ha.stop()
	defer hb.stop()
	online := func(h *callHub) func() bool {
		return func() bool { h.mu.Lock(); defer h.mu.Unlock(); return h.online }
	}
	waitFor(t, "both online", 3*time.Second, func() bool { return online(ha)() && online(hb)() })
	hb.request("bbbb-bbbb")
	if !strings.Contains(hb.note, "собственный") {
		t.Fatal(hb.note)
	}
	hb.request("k7qm 4xht")
	waitFor(t, "the request arrives", 3*time.Second, func() bool { ha.mu.Lock(); defer ha.mu.Unlock(); return len(ha.requests) == 1 })
	v := ha.view(nil, a.code)
	if r := v["requests"].([]requestView); r[0].Name != "Петя" || v["code"] != "K7QM-4XHT" {
		t.Fatal(v)
	}
	ha.answer(v["requests"].([]requestView)[0].ID, true)
	waitFor(t, "both are friends", 3*time.Second, func() bool {
		a.mu.Lock()
		defer a.mu.Unlock()
		b.mu.Lock()
		defer b.mu.Unlock()
		return len(a.list) == 1 && len(b.list) == 1
	})
	if a.list[0].Key != b.list[0].Key || !validKey(a.list[0].Key) || a.list[0].Name != "Петя" || b.list[0].Name != "Миша" {
		t.Fatal(a.list, b.list)
	}
	if !strings.Contains(viewMap(hb.view(nil, "")).get("callNote"), "теперь в друзьях") {
		t.Fatal(hb.note)
	}
	// Declined.
	hb.request("K7QM-4XHT")
	waitFor(t, "the second request", 3*time.Second, func() bool { ha.mu.Lock(); defer ha.mu.Unlock(); return len(ha.requests) == 1 })
	ha.answer(ha.requests[0].Conn, false)
	waitFor(t, "declined", 3*time.Second, func() bool { return strings.Contains(viewMap(hb.view(nil, "")).get("callNote"), "не принял") })
	// A code nobody waits on.
	hb.request("ZZZZ-ZZZZ")
	waitFor(t, "offline", 3*time.Second, func() bool { return strings.Contains(viewMap(hb.view(nil, "")).get("callNote"), "не в сети") })
	// A second copy of the app keeps knocking but leaves the inbox alone.
	hc := testHub(&testFriends{me: "Миша 2", code: "K7QM4XHT"})
	hc.start()
	defer hc.stop()
	waitFor(t, "the copy is online", 3*time.Second, online(hc))
	hc.mu.Lock()
	inbox := hc.inbox
	hc.mu.Unlock()
	if inbox {
		t.Fatal("the inbox belongs to the first copy")
	}
}

// 11.10.1: a knocker that came up under a temporary id (the old
// connection still held the inbox) takes the inbox back once it is free,
// and friend requests to its code arrive again.
func TestFriendInboxReclaim(t *testing.T) {
	fakePeerJS(t)
	old := reclaimEvery.Swap(int64(200 * time.Millisecond))
	t.Cleanup(func() { reclaimEvery.Store(old) })
	stale, err := dialPeerJS(context.Background(), inboxID("K7QM4XHT"))
	if err != nil {
		t.Fatal(err)
	}
	a := &testFriends{me: "Миша", code: "K7QM4XHT"}
	b := &testFriends{me: "Петя", code: "BBBBBBBB"}
	ha, hb := testHub(a), testHub(b)
	ha.start()
	hb.start()
	defer ha.stop()
	defer hb.stop()
	state := func(h *callHub) (bool, bool) { h.mu.Lock(); defer h.mu.Unlock(); return h.online, h.inbox }
	waitFor(t, "online without the inbox", 3*time.Second, func() bool { on, _ := state(ha); on2, _ := state(hb); return on && on2 })
	if _, in := state(ha); in {
		t.Fatal("the inbox is still held")
	}
	time.Sleep(500 * time.Millisecond)
	if on, in := state(ha); !on || in {
		t.Fatal("reclaimed a held inbox", on, in)
	}
	stale.close()
	waitFor(t, "the inbox is reclaimed", 3*time.Second, func() bool { on, in := state(ha); return on && in })
	hb.request("K7QM-4XHT")
	waitFor(t, "the request arrives", 3*time.Second, func() bool { ha.mu.Lock(); defer ha.mu.Unlock(); return len(ha.requests) == 1 })
	ha.answer(ha.requests[0].Conn, true)
	waitFor(t, "both are friends", 3*time.Second, func() bool {
		a.mu.Lock()
		defer a.mu.Unlock()
		b.mu.Lock()
		defer b.mu.Unlock()
		return len(a.list) == 1 && len(b.list) == 1
	})
}

type viewMap map[string]any

func (v viewMap) get(k string) string { s, _ := v[k].(string); return s }

func TestFriendCodeFormat(t *testing.T) {
	for in, want := range map[string]string{"k7qm-4xht": "K7QM4XHT", " K7QM 4XHT ": "K7QM4XHT", "K7QM-4XH0": "", "K7Q!": "", "": ""} {
		if got := normCode(in); got != want {
			t.Errorf("%q: %q", in, got)
		}
	}
	c := newFriendCode()
	if len(c) != 8 || normCode(c) != c || showCode(c)[4] != '-' {
		t.Fatal(c)
	}
	if inboxID("AAAAAAAA") == inboxID("AAAAAAAB") || !strings.HasPrefix(wantRoom(randomHex(32)), "w") {
		t.Fatal("ids")
	}
}

// 11.8.1: «Добавить» right after the app opens waits for the meeting server
// instead of failing; an unreachable server is named with the reason.
func TestFriendCodeWaitsForServer(t *testing.T) {
	fakePeerJS(t)
	a := &testFriends{me: "Миша", code: "K7QM4XHT"}
	ha := testHub(a)
	ha.start()
	defer ha.stop()
	waitFor(t, "online", 3*time.Second, func() bool { ha.mu.Lock(); defer ha.mu.Unlock(); return ha.online })
	hb := testHub(&testFriends{me: "Петя", code: "BBBBBBBB"})
	defer hb.stop()
	hb.request("K7QM-4XHT") // hb has not even started
	if n := viewMap(hb.view(nil, "")).get("callNote"); !strings.Contains(n, "Подключаемся") {
		t.Fatal(n)
	}
	waitFor(t, "the request arrives", 5*time.Second, func() bool { ha.mu.Lock(); defer ha.mu.Unlock(); return len(ha.requests) == 1 })

	// 11.9.2: clicks while it waits send one request, with the last code
	hd := testHub(&testFriends{me: "Оля", code: "DDDDDDDD"})
	defer hd.stop()
	hd.request("ZZZZ-ZZZZ")
	hd.request("ZZZZ-ZZZY")
	hd.request("K7QM-4XHT")
	waitFor(t, "one request from the waiting hub", 5*time.Second, func() bool { ha.mu.Lock(); defer ha.mu.Unlock(); return len(ha.requests) == 2 })
	time.Sleep(600 * time.Millisecond)
	ha.mu.Lock()
	n := len(ha.requests)
	ha.mu.Unlock()
	hd.mu.Lock()
	sent := hd.out
	hd.mu.Unlock()
	if n != 2 || sent == nil || sent.code != "K7QM4XHT" {
		t.Fatalf("requests %d, sent %+v, note %q", n, sent, viewMap(hd.view(nil, "")).get("callNote"))
	}

	// a server that refuses connections
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	addr := l.Addr().String()
	l.Close()
	t.Setenv("VT_PEERJS", "ws://"+addr+"/")
	defer func(d time.Duration) { serverWait = d }(serverWait)
	serverWait = 1500 * time.Millisecond
	hc := testHub(&testFriends{me: "Петя", code: "CCCCCCCC"})
	defer hc.stop()
	hc.request("K7QM-4XHT")
	waitFor(t, "the reason", 5*time.Second, func() bool {
		n := viewMap(hc.view(nil, "")).get("callNote")
		return strings.Contains(n, "Нет связи ни с одним сервером встреч") && strings.Contains(n, "отказал")
	})
}
