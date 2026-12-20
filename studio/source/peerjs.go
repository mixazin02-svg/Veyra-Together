// SPDX-License-Identifier: GPL-3.0-only
package main

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"net/url"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/gorilla/websocket"
)

// Minimal PeerJS 1.5 client for the native guest (10.0). It speaks the same
// signalling protocol as peerjs.min.js in the panel, so a guest without
// WebView2 meets an owner whose panel still runs PeerJS in the browser:
//
//	wss://0.peerjs.com/peerjs?key=peerjs&id=…&token=…&version=1.5.5
//	→ OPEN | ID-TAKEN | ERROR | EXPIRE | OFFER | ANSWER | CANDIDATE | LEAVE
//	← HEARTBEAT every 5 s, OFFER / CANDIDATE with {type:"data", connectionId, …}

const peerJSVersion = "1.5.5"

// peerJSBase is the PeerJS cloud server; VT_PEERJS points tests at a local one.
func peerJSBase() string {
	if v := os.Getenv("VT_PEERJS"); strings.HasPrefix(v, "ws://127.0.0.1:") || strings.HasPrefix(v, "wss://") {
		return strings.TrimSuffix(v, "/") + "/"
	}
	return "wss://0.peerjs.com:443/"
}

type peerMsg struct {
	Type    string          `json:"type"`
	Src     string          `json:"src,omitempty"`
	Dst     string          `json:"dst,omitempty"`
	Payload json.RawMessage `json:"payload,omitempty"`
}

type peerJS struct {
	backup bool
	ws     *websocket.Conn
	id     string
	wmu    sync.Mutex
	in     chan peerMsg
	done   chan struct{}
	once   sync.Once
}

func randomHex(n int) string {
	b := make([]byte, n)
	rand.Read(b)
	return hex.EncodeToString(b)
}

func randomUUID() string {
	b := make([]byte, 16)
	rand.Read(b)
	b[6] = b[6]&0x0f | 0x40
	b[8] = b[8]&0x3f | 0x80
	h := hex.EncodeToString(b)
	return h[:8] + "-" + h[8:12] + "-" + h[12:16] + "-" + h[16:20] + "-" + h[20:]
}

var errPeerUnavailable = errors.New("peer-unavailable")

// dialPeerJS registers id with the server and returns once it answered OPEN.
func dialPeerJS(ctx context.Context, id string) (*peerJS, error) {
	return dialWithBackup(ctx, id, peerJSBase(), backupServer())
}
func dialPeerAt(ctx context.Context, id, base string) (*peerJS, error) {
	u := base + "peerjs?key=peerjs&id=" + url.QueryEscape(id) + "&token=" + randomHex(6) + "&version=" + peerJSVersion
	d := websocket.Dialer{HandshakeTimeout: 10 * time.Second, Proxy: peerProxy}
	ws, resp, err := d.DialContext(ctx, u, peerHeaders())
	if err != nil {
		if errors.Is(err, websocket.ErrBadHandshake) && resp != nil {
			return nil, newPeerHTTPError(resp)
		}
		return nil, err
	}
	// A successful WebSocket upgrade can still stall before OPEN.
	// Cancel only the registration read, never the active connection.
	stopClose := context.AfterFunc(ctx, func() { ws.Close() })
	defer stopClose()
	ws.SetReadLimit(1 << 20)
	p := &peerJS{ws: ws, id: id, in: make(chan peerMsg, 64), done: make(chan struct{})}
	ws.SetReadDeadline(time.Now().Add(10 * time.Second))
	for {
		var m peerMsg
		if err := ws.ReadJSON(&m); err != nil {
			ws.Close()
			return nil, err
		}
		switch m.Type {
		case "OPEN":
			if !stopClose() {
				ws.Close()
				return nil, ctx.Err()
			}
			ws.SetReadDeadline(time.Time{})
			go p.read()
			go p.heartbeat()
			return p, nil
		case "ID-TAKEN":
			ws.Close()
			return nil, errors.New("unavailable-id")
		case "ERROR", "INVALID-KEY":
			ws.Close()
			return nil, errPeerServer
		}
	}
}

func (p *peerJS) read() {
	defer p.close()
	for {
		var m peerMsg
		if err := p.ws.ReadJSON(&m); err != nil {
			return
		}
		select {
		case p.in <- m:
		case <-p.done:
			return
		}
	}
}

func (p *peerJS) heartbeat() {
	t := time.NewTicker(5 * time.Second)
	defer t.Stop()
	for {
		select {
		case <-p.done:
			return
		case <-t.C:
			if p.send(peerMsg{Type: "HEARTBEAT"}) != nil {
				p.close()
				return
			}
		}
	}
}

func (p *peerJS) send(m peerMsg) error {
	p.wmu.Lock()
	defer p.wmu.Unlock()
	p.ws.SetWriteDeadline(time.Now().Add(3 * time.Second))
	return p.ws.WriteJSON(m)
}

func (p *peerJS) close() {
	p.once.Do(func() {
		close(p.done)
		p.ws.Close()
	})
}

// PeerJS payloads of a data connection.
type pjSDP struct {
	Type string `json:"type"`
	SDP  string `json:"sdp"`
}
type pjOffer struct {
	SDP           pjSDP  `json:"sdp"`
	Type          string `json:"type"`
	ConnectionID  string `json:"connectionId"`
	Label         string `json:"label"`
	Reliable      bool   `json:"reliable"`
	Serialization string `json:"serialization"`
}
type pjCandidate struct {
	Candidate    json.RawMessage `json:"candidate"`
	Type         string          `json:"type"`
	ConnectionID string          `json:"connectionId"`
}
type pjAnswer struct {
	SDP          pjSDP  `json:"sdp"`
	Type         string `json:"type"`
	ConnectionID string `json:"connectionId"`
}
