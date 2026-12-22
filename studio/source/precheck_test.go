// SPDX-License-Identifier: GPL-3.0-only
package main

import (
	"context"
	"encoding/json"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gorilla/websocket"
	"github.com/pion/stun/v4"
)

// stunServer answers with the address it sees, its port shifted by shift.
func stunServer(t *testing.T, shift int) string {
	t.Helper()
	c, err := net.ListenPacket("udp4", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { c.Close() })
	go func() {
		buf := make([]byte, 1500)
		for {
			n, from, err := c.ReadFrom(buf)
			if err != nil {
				return
			}
			m := &stun.Message{Raw: append([]byte(nil), buf[:n]...)}
			if m.Decode() != nil {
				continue
			}
			a := from.(*net.UDPAddr)
			r, _ := stun.Build(m, stun.BindingSuccess, &stun.XORMappedAddress{IP: a.IP, Port: a.Port + shift})
			c.WriteTo(r.Raw, from)
		}
	}()
	return c.LocalAddr().String()
}

func TestProbeNAT(t *testing.T) {
	ctx := context.Background()
	a, b, moved := stunServer(t, 0), stunServer(t, 0), stunServer(t, 7)
	if r := probeNAT(ctx, []string{a, b}); r.kind != natOpen {
		t.Fatal("open", r)
	}
	if r := probeNAT(ctx, []string{a, moved}); r.kind != natStrict {
		t.Fatal("strict", r)
	}
	if r := probeNAT(ctx, []string{a, a}); r.kind != natOne {
		t.Fatal("one", r)
	}
	dead, _ := net.ListenPacket("udp4", "127.0.0.1:0")
	defer dead.Close()
	start := time.Now()
	if r := probeNAT(ctx, []string{dead.LocalAddr().String()}); r.kind != natClosed || time.Since(start) > 6*time.Second {
		t.Fatal("closed", r, time.Since(start))
	}
}

func emptyFriends(t *testing.T) {
	dir, old := t.TempDir(), friendsDir
	friendsDir = func() (string, error) { return dir, nil }
	t.Cleanup(func() { friendsDir = old })
}

// Every line of both checks ends with a verdict, and a new check replaces
// the old one.
func TestPreCheck(t *testing.T) {
	up := websocket.Upgrader{CheckOrigin: func(*http.Request) bool { return true }}
	peers := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if ws, err := up.Upgrade(w, r, nil); err == nil {
			ws.WriteJSON(map[string]string{"type": "OPEN"})
			ws.ReadMessage()
			ws.Close()
		}
	}))
	defer peers.Close()
	t.Setenv("VT_PEERJS", "ws"+strings.TrimPrefix(peers.URL, "http")+"/")
	emptyFriends(t)
	releaseCache.Lock()
	releaseCache.at, releaseCache.data = time.Now(), []byte(`{"releases":[]}`) // nothing newer, no network
	releaseCache.Unlock()
	defer func() {
		releaseCache.Lock()
		releaseCache.data = nil
		releaseCache.Unlock()
	}()
	defer func(s []string, f func(context.Context, func(), func([]float32)) error) {
		stunServers, runSpeaker = s, f
	}(stunServers, runSpeaker)
	stunServers = []string{stunServer(t, 0), stunServer(t, 0)}
	runSpeaker = func(ctx context.Context, opened func(), fill func([]float32)) error {
		opened()
		<-ctx.Done()
		return ctx.Err()
	}
	old := current
	current = &bridge{}
	defer func() { current = old }()
	p := &preCheck{}
	wait := func() map[string]checkItem {
		t.Helper()
		for end := time.Now().Add(checkTime + 2*time.Second); time.Now().Before(end); time.Sleep(20 * time.Millisecond) {
			var st checkState
			if err := json.Unmarshal(p.command([]byte(`{"op":"check-state"}`)), &st); err != nil {
				t.Fatal(err)
			}
			if !st.Running {
				all := map[string]checkItem{}
				for _, it := range st.Items {
					if it.State != "ok" && it.State != "warn" && it.State != "bad" || it.Text == "" {
						t.Fatalf("%+v", it)
					}
					all[it.ID] = it
				}
				return all
			}
		}
		t.Fatal("the check did not end")
		return nil
	}
	p.command([]byte(`{"op":"check-start","role":"guest","route":"auto","gpu":true}`))
	p.command([]byte(`{"op":"check-start","role":"owner","route":"auto","source":2}`))
	all := wait()
	if len(all) != 7 || all["source"].State != "ok" || all["meeting"].State != "ok" || all["path"].State != "ok" || all["control"].State != "warn" || all["control"].Fix != "xbox" {
		t.Fatalf("%+v", all)
	}
	p.command([]byte(`{"op":"check-start","role":"guest","route":"turn","gpu":false}`))
	all = wait()
	if len(all) != 6 || all["speaker"].State != "ok" || all["decoder"].State != "warn" || all["path"].State != "bad" {
		t.Fatalf("%+v", all)
	}
	p.command([]byte(`{"op":"check-stop"}`))
	if len(p.st.Items) != 0 {
		t.Fatal("not cleared")
	}
}

func TestFriendVersion(t *testing.T) {
	emptyFriends(t)
	if err := addFriend("00112233445566778899aabbccddeeff", "Петя"); err != nil {
		t.Fatal(err)
	}
	noteFriendVersion("00112233445566778899aabbccddeeff", "13.2.0")
	noteFriendVersion("ffff", "1.0.0")
	if f := loadFriends().Friends; len(f) != 1 || f[0].Ver != "13.2.0" {
		t.Fatal(f)
	}
}
