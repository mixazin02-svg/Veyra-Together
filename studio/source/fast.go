package main

import (
	"github.com/gorilla/websocket"
	"net/http"
	"time"
)

// Reuse a single loopback connection for the entire control grant. A socket
// created under an earlier grant cannot push input into a later session.
func (b *bridge) inputSocket(w http.ResponseWriter, r *http.Request, origin, secret string) {
	up := websocket.Upgrader{HandshakeTimeout: 2 * time.Second, CheckOrigin: func(r *http.Request) bool { return r.Header.Get("Origin") == origin }}
	c, err := up.Upgrade(w, r, nil)
	if err != nil {
		return
	}
	defer c.Close()
	c.SetReadLimit(64)
	c.SetReadDeadline(time.Now().Add(2 * time.Second))
	kind, msg, err := c.ReadMessage()
	if err != nil || kind != websocket.TextMessage || string(msg) != secret {
		return
	}
	b.Lock()
	if !b.armed || b.ended || b.pad == nil {
		b.Unlock()
		return
	}
	grant := b.grant
	b.Unlock()
	reply := func(value string) error {
		c.SetWriteDeadline(time.Now().Add(400 * time.Millisecond))
		return c.WriteMessage(websocket.TextMessage, []byte(value))
	}
	if reply("ready") != nil {
		return
	}
	for {
		c.SetReadDeadline(time.Now().Add(5 * time.Second))
		kind, msg, err = c.ReadMessage()
		if err != nil || kind != websocket.BinaryMessage || len(msg) != 12 {
			return
		}
		b.Lock()
		if grant != b.grant || !b.armed || b.ended || b.pad == nil {
			b.Unlock()
			return
		}
		status := b.apply(report(msg))
		effect := b.buzz
		sendEffect := status == "ok" && !b.buzzAt.IsZero() && time.Since(b.buzzAt) < 180*time.Millisecond
		b.buzzAt = time.Time{}
		b.Unlock()
		if sendEffect {
			c.SetWriteDeadline(time.Now().Add(400 * time.Millisecond))
			if c.WriteMessage(websocket.BinaryMessage, effect[:]) != nil {
				return
			}
		}
		if reply(status) != nil || status == "lost" {
			return
		}
	}
}

func (b *bridge) apply(p report) string {
	p[1] &= 0xf3
	if !b.armed || b.pad == nil || !b.focusOK() {
		b.neutral()
		return "wait"
	}
	if !b.pad.write(p) {
		b.stop()
		return "lost"
	}
	b.active = true
	b.last = time.Now()
	return "ok"
}
