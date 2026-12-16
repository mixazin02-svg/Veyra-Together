// SPDX-License-Identifier: GPL-3.0-only
package main

import (
	"encoding/json"
	"strings"
	"testing"
)

// 10.7: friends are added over a live session and kept in friends-v10.json.
func TestFriends(t *testing.T) {
	dir := t.TempDir()
	old := friendsDir
	friendsDir = func() (string, error) { return dir, nil }
	defer func() { friendsDir = old }()
	h := &friendHub{}
	var st struct {
		Me       string       `json:"me"`
		List     []friendView `json:"list"`
		Live     bool         `json:"live"`
		Sent     bool         `json:"sent"`
		Note     string       `json:"note"`
		Incoming string       `json:"incoming"`
	}
	read := func(raw []byte) {
		st.Incoming = ""
		if err := json.Unmarshal(raw, &st); err != nil {
			t.Fatal(err)
		}
	}
	read(h.command([]byte(`{"op":"friend-name","name":"  Миша\u0007 "}`)))
	if st.Me != "Миша" || len(st.List) != 0 || st.Live {
		t.Fatalf("name %+v", st)
	}
	read(h.command([]byte(`{"op":"friend-offer"}`)))
	if st.Sent || !strings.Contains(st.Note, "во время сеанса") {
		t.Fatalf("offer without a session %+v", st)
	}
	var out []map[string]map[string]string
	gen := h.attach(func(v any) {
		b, _ := json.Marshal(v)
		var m map[string]map[string]string
		json.Unmarshal(b, &m)
		out = append(out, m)
	})
	read(h.command([]byte(`{"op":"friend-offer"}`)))
	if !st.Sent || len(out) != 1 || out[0]["friend"]["op"] != "offer" || out[0]["friend"]["name"] != "Миша" || !validKey(out[0]["friend"]["key"]) {
		t.Fatalf("offer %+v %v", st, out)
	}
	key := out[0]["friend"]["key"]
	h.message(json.RawMessage(`{"op":"accept","key":"` + strings.Repeat("0", 64) + `","name":"Чужой"}`))
	read(h.state())
	if len(st.List) != 0 {
		t.Fatal("an accept for another key is ignored")
	}
	h.message(json.RawMessage(`{"op":"accept","key":"` + key + `","name":"Петя"}`))
	read(h.state())
	if len(st.List) != 1 || st.List[0].Name != "Петя" || st.Sent {
		t.Fatalf("accepted %+v", st)
	}
	// the other side offers: accept stores it and answers
	other := strings.Repeat("ab", 32)
	h.message(json.RawMessage(`{"op":"offer","key":"` + other + `","name":"Вася"}`))
	read(h.state())
	if st.Incoming != "Вася" {
		t.Fatalf("incoming %+v", st)
	}
	read(h.command([]byte(`{"op":"friend-accept","on":true}`)))
	if len(st.List) != 2 || out[len(out)-1]["friend"]["op"] != "accept" || out[len(out)-1]["friend"]["key"] != other {
		t.Fatalf("accept %+v %v", st, out)
	}
	byName := func(n string) friendView {
		for _, x := range st.List {
			if x.Name == n {
				return x
			}
		}
		t.Fatalf("no %s in %+v", n, st.List)
		return friendView{}
	}
	f, ok := findFriend(byName("Вася").ID)
	if !ok || f.Key != other || friendRoom(other) != friendRoom(f.Key) || len(friendRoom(other)) != 25 || friendRoom(other) == friendRoom(key) {
		t.Fatal("room", f, friendRoom(other))
	}
	h.detach(gen + 1)
	if read(h.state()); !st.Live {
		t.Fatal("an old session does not detach a newer one")
	}
	h.detach(gen)
	// 11.0: favourites first, blocked last; a session goes into the history
	petya := byName("Петя")
	read(h.command([]byte(`{"op":"friend-fav","id":"` + byName("Вася").ID + `","on":true}`)))
	if st.List[0].Name != "Вася" || !st.List[0].Fav {
		t.Fatalf("favourite first %+v", st.List)
	}
	read(h.command([]byte(`{"op":"friend-block","id":"` + byName("Вася").ID + `","on":true}`)))
	if st.List[1].Name != "Вася" || !st.List[1].Blocked {
		t.Fatalf("blocked last %+v", st.List)
	}
	if f, _ := findFriend(byName("Вася").ID); !f.Blocked {
		t.Fatal("block not saved")
	}
	read(h.command([]byte(`{"op":"friend-block","id":"` + byName("Вася").ID + `","on":false}`)))
	for i := 0; i < friendHistory+2; i++ {
		touchFriend(key, "owner")
	}
	touchFriend(key, "guest")
	read(h.state())
	if p := byName("Петя"); p.Count != friendHistory+3 || len(p.History) != friendHistory || p.History[friendHistory-1].Role != "guest" || p.Last == 0 {
		t.Fatalf("history %+v", p)
	}
	read(h.command([]byte(`{"op":"friend-remove","id":"` + petya.ID + `"}`)))
	if st.Live || len(st.List) != 1 || st.List[0].Name != "Вася" {
		t.Fatalf("remove %+v", st)
	}
	if n := cleanName(strings.Repeat("я", 40)); len([]rune(n)) != 32 {
		t.Fatal("long name", n)
	}
	h.message(json.RawMessage(`{"op":"offer","key":"zz","name":"x"}`))
	if read(h.state()); st.Incoming != "" {
		t.Fatal("a bad key is ignored")
	}
}
