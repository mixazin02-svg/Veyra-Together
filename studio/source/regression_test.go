// SPDX-License-Identifier: GPL-3.0-only
package main

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gorilla/websocket"
	rtc "github.com/pion/webrtc/v4"
)

func regressionPeer(t *testing.T, run func(*websocket.Conn)) {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		up := websocket.Upgrader{CheckOrigin: func(*http.Request) bool { return true }}
		ws, err := up.Upgrade(w, r, nil)
		if err != nil {
			t.Error(err)
			return
		}
		defer ws.Close()
		run(ws)
	}))
	t.Cleanup(srv.Close)
	t.Setenv("VT_PEERJS", "ws://"+strings.TrimPrefix(srv.URL, "http://"))
}

func TestRegressionCancelDuringRegistration(t *testing.T) {
	ready := make(chan struct{})
	regressionPeer(t, func(ws *websocket.Conn) {
		close(ready)
		ws.SetReadDeadline(time.Now().Add(6 * time.Second))
		ws.ReadMessage()
	})
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	result := make(chan error, 1)
	go func() {
		p, err := dialPeerJS(ctx, "cancel")
		if p != nil {
			p.close()
		}
		result <- err
	}()
	select {
	case <-ready:
	case <-time.After(4 * time.Second):
		t.Fatal("websocket not upgraded")
	}
	cancel()
	select {
	case err := <-result:
		if err == nil {
			t.Fatal("registration succeeded without OPEN")
		}
	case <-time.After(2 * time.Second):
		t.Fatal("registration stuck on cancelled socket")
	}
}

func TestRegressionOwnerLosesRoom(t *testing.T) {
	regressionPeer(t, func(ws *websocket.Conn) {
		ws.WriteJSON(peerMsg{Type: "OPEN"})
		ws.WriteJSON(peerMsg{Type: "HEARTBEAT"})
		time.Sleep(300 * time.Millisecond)
	})
	defer func(d time.Duration) { meetLost = d }(meetLost)
	meetLost = time.Second // 14.1: a point waits for the server to come back
	ctx, cancel := context.WithTimeout(context.Background(), 4*time.Second)
	defer cancel()
	o := &nativeOwner{run: 1}
	o.session(ctx, 1, ownerConfig{Code: "123456"}, nil)
	if ctx.Err() != nil || o.st.Phase != "ended" || o.st.Code != "" || !strings.Contains(o.st.Error, "прервалась") {
		t.Fatalf("room not invalidated: %+v", o.st)
	}
}

func TestRegressionStaleSession(t *testing.T) {
	o := &nativeOwner{run: 2}
	o.updateRun(1, func(s *ownerState) { s.Armed = true })
	o.finish(1, "late", true)
	if o.st.Armed || o.st.Error != "" || o.run != 2 {
		t.Fatal("late owner callback")
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	g := &nativeGuest{run: 2, cancel: cancel}
	g.finish(1, "late", true)
	if ctx.Err() != nil {
		t.Fatal("old guest cancelled new session")
	}
	g.finish(2, "done", false)
	g.updateRun(2, func(s *guestState) { s.Audio = true })
	if ctx.Err() == nil || g.st.Audio || g.st.Phase != "ended" {
		t.Fatal("guest activity after shutdown")
	}
}

func TestRegressionRoutePolicy(t *testing.T) {
	pc, err := fastPC(nil, false, true, false)
	if err != nil {
		t.Fatal(err)
	}
	defer pc.Close()
	if cfg := pc.GetConfiguration(); cfg.ICETransportPolicy != rtc.ICETransportPolicyRelay || len(cfg.ICEServers) != 0 {
		t.Fatal("fast input allowed direct fallback")
	}
	ice := []rtc.ICEServer{{URLs: []string{"stun:example.org:3478"}}}
	local, err := fastPC(ice, true, false, false)
	if err != nil {
		t.Fatal(err)
	}
	defer local.Close()
	if len(local.GetConfiguration().ICEServers) != 0 || len(mediaConfig(true, nil).ICEServers) != 0 {
		t.Fatal("unexpected external ICE server in LAN mode")
	}
}

func TestRegressionOldInputChannel(t *testing.T) {
	var tx padSender
	first, second := new(rtc.DataChannel), new(rtc.DataChannel)
	stopped, cancel := context.WithCancel(context.Background())
	cancel()
	tx.attachContext(context.Background(), second)
	tx.attachContext(stopped, first)
	tx.gateFor(first, true, 2, 500, nil)
	if tx.dc != second || tx.gate {
		t.Fatal("obsolete input stream changed active controller")
	}
	tx.gateFor(second, true, 2, 500, nil)
	tx.detach(first)
	if !tx.gate {
		t.Fatal("detaching stale channel interrupted current one")
	}
	tx.detach(second)
	if tx.gate {
		t.Fatal("control still enabled after detach")
	}
}
