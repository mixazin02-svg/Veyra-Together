// SPDX-License-Identifier: GPL-3.0-only
package main

import (
	"context"
	"encoding/binary"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"runtime"
	"strings"
	"testing"
	"time"

	rtc "github.com/pion/webrtc/v4"
)

func TestKeyboardReport(t *testing.T) {
	held := map[keyID]bool{keyButtons[0]: true, keyButtons[7]: true, keyButtons[12]: true, keyAxes[3]: true, keyAxes[4]: true}
	r := keyboardReport(func(k keyID) bool { return held[k] })
	if b := binary.LittleEndian.Uint16(r[:2]); b != 4096|1 {
		t.Fatalf("buttons %d", b)
	}
	if r[2] != 0 || r[3] != 255 {
		t.Fatalf("triggers %d %d", r[2], r[3])
	}
	ax := func(i int) int16 { return int16(binary.LittleEndian.Uint16(r[4+2*i:])) }
	if ax(0) != 0 || ax(1) != 32767 || ax(2) != -32767 || ax(3) != 0 {
		t.Fatalf("axes %d %d %d %d", ax(0), ax(1), ax(2), ax(3))
	}
	// Opposite keys cancel, as in the panel.
	held = map[keyID]bool{keyAxes[0]: true, keyAxes[1]: true}
	if r := keyboardReport(func(k keyID) bool { return held[k] }); r != (report{}) {
		t.Fatalf("opposite keys %v", r)
	}
}

func TestTurnSettings(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("XDG_CACHE_HOME", dir)
	t.Setenv("HOME", dir)
	t.Setenv("LocalAppData", dir) // os.UserCacheDir on Windows
	if _, err := (turnConfig{Kind: "metered", Project: "bad name", APIKey: "k"}).clean(); err == nil {
		t.Fatal("bad Metered name accepted")
	}
	if _, err := (turnConfig{Kind: "custom", URL: "http://x"}).clean(); err == nil {
		t.Fatal("bad TURN url accepted")
	}
	if err := saveTurn(turnConfig{Kind: "metered", Project: "https://My-App.metered.live/", APIKey: " secret "}); err != nil {
		t.Fatal(err)
	}
	got, ok := loadTurn()
	if !ok || got.Project != "my-app" || got.APIKey != "secret" || got.label() != "my-app.metered.live" {
		t.Fatalf("loaded %+v %v", got, ok)
	}
	// The state shown by Qt names the application, never the key.
	var st guestState
	json.Unmarshal(guest.command(nil), &st)
	if st.Turn != "my-app.metered.live" {
		t.Fatalf("state turn %q", st.Turn)
	}
	if raw := guest.command(nil); strings.Contains(string(raw), "secret") {
		t.Fatal("key in state")
	}
	p, _ := turnFile()
	if fi, err := os.Stat(p); err != nil || (runtime.GOOS != "windows" && fi.Mode().Perm() != 0600) {
		t.Fatalf("file %v %v", fi, err)
	}

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/v1/turn/credentials" || r.URL.Query().Get("apiKey") != "secret" {
			w.WriteHeader(401)
			return
		}
		w.Write([]byte(`[{"urls":"stun:stun.relay.metered.ca:80"},{"urls":["turn:a.relay.metered.ca:80","turns:a.relay.metered.ca:443?transport=tcp","https://x"],"username":"u","credential":"c"}]`))
	}))
	defer srv.Close()
	base := meteredBase
	meteredBase = func(string) string { return srv.URL }
	defer func() { meteredBase = base }()
	ice, err := got.servers(context.Background())
	if err != nil || len(ice) != 2 || ice[1].URLs[0] != "turns:a.relay.metered.ca:443?transport=tcp" || ice[0].Username != "u" {
		t.Fatalf("servers %+v %v", ice, err)
	}
	got.APIKey = "wrong"
	if _, err := got.servers(context.Background()); err == nil {
		t.Fatal("refused key accepted")
	}
	custom := turnConfig{Kind: "custom", URL: "turns:relay.example.org:443?transport=tcp", User: "a", Pass: "b"}
	if ice, err := custom.servers(context.Background()); err != nil || ice[0].Credential != "b" {
		t.Fatalf("custom %+v %v", ice, err)
	}
	pc, err := guestPC(guestConfig{Route: "turn", ICE: ice})
	if err != nil {
		t.Fatal(err)
	}
	if pc.GetConfiguration().ICETransportPolicy != rtc.ICETransportPolicyRelay {
		t.Fatal("TURN route must be relay only")
	}
	pc.Close()
	saveTurn(turnConfig{})
	if _, ok := loadTurn(); ok {
		t.Fatal("forget failed")
	}
}

func TestKeyboardPadOverlay(t *testing.T) {
	old := readKeys
	defer func() { readKeys = old }()
	readKeys = func() func(keyID) bool { return func(k keyID) bool { return k == keyButtons[0] } }
	focused := true
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() { keyboardPad(ctx, func() bool { return true }, func() bool { return focused }); close(done) }()
	overlay := func() report { sender.mu.Lock(); defer sender.mu.Unlock(); return sender.overlay }
	bits := func() uint16 { r := overlay(); return binary.LittleEndian.Uint16(r[:2]) }
	for i := 0; i < 200 && bits() != 4096; i++ {
		time.Sleep(time.Millisecond)
	}
	if bits() != 4096 {
		t.Fatal("Space did not press A")
	}
	cancel()
	<-done
	if overlay() != (report{}) {
		t.Fatal("overlay kept after the session")
	}
}
