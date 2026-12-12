package main

import (
	"net/http"
	"sync/atomic"
	"time"

	"github.com/gorilla/websocket"
)

var owner atomic.Uint32

type player struct {
	conn  *websocket.Conn
	queue chan []byte
	done  chan struct{}
	ready bool
}

type veyraPad struct{ link *player }

func (d *veyraPad) write(p report) bool {
	if !d.link.ready {
		return false
	}
	d.link.send(p[:])
	return true
}
func (d *veyraPad) close() { d.link.send(nil) }
func (p *player) send(data []byte) {
	// Only keep the newest sample. Never delay a cancellation behind old input.
	select {
	case <-p.queue:
	default:
	}
	p.queue <- data
}

func (b *bridge) socket(w http.ResponseWriter, r *http.Request) {
	up := websocket.Upgrader{HandshakeTimeout: 2 * time.Second, CheckOrigin: func(r *http.Request) bool {
		o := r.Header.Get("Origin")
		return o == "null" || o == "" || o == "about:blank"
	}}
	c, err := up.Upgrade(w, r, nil)
	if err != nil {
		return
	}
	defer c.Close()
	c.SetReadLimit(128)
	c.SetReadDeadline(time.Now().Add(2 * time.Second))
	kind, msg, err := c.ReadMessage()
	if err != nil || kind != websocket.TextMessage || len(msg) != 64 {
		return
	}
	b.Lock()
	if b.playerKey != string(msg) || b.client != nil {
		b.Unlock()
		return
	}
	p := &player{conn: c, queue: make(chan []byte, 1), done: make(chan struct{})}
	b.client = p
	b.Unlock()
	defer func() {
		b.Lock()
		defer b.Unlock()
		if b.client == p {
			b.stop()
			b.client = nil
			close(p.done)
		}
	}()
	go func() {
		for {
			select {
			case <-p.done:
				return
			case data := <-p.queue:
				c.SetWriteDeadline(time.Now().Add(250 * time.Millisecond))
				if c.WriteMessage(websocket.BinaryMessage, data) != nil {
					c.Close()
					return
				}
			}
		}
	}()
	for {
		c.SetReadDeadline(time.Now().Add(2300 * time.Millisecond))
		kind, msg, err = c.ReadMessage()
		if err == nil && kind == websocket.BinaryMessage && len(msg) == 4 {
			b.Lock()
			if b.client == p && p.ready && b.armed && b.active && !b.ended && b.focusOK() && time.Since(b.last) < 300*time.Millisecond {
				copy(b.buzz[:], msg)
				b.buzzAt = time.Now()
			}
			b.Unlock()
			continue
		}
		if err != nil || kind != websocket.TextMessage || string(msg) != "ready" && string(msg) != "wait" {
			return
		}
		b.Lock()
		if b.client == p {
			p.ready = string(msg) == "ready"
			if !p.ready && b.pad != nil {
				b.stop()
			}
		}
		b.Unlock()
	}
}

func acceptsWindow(active, veyra, connect uint32) bool {
	return active != 0 && (active == veyra || active == connect)
}
func (b *bridge) focusOK() bool {
	return (b.armed && b.background) || focused()
}
func (b *bridge) status() string {
	if owner.Load() == 0 {
		return "idle"
	}
	if b.client == nil {
		return "launched"
	}
	if !b.client.ready {
		return "loading"
	}
	return "ready"
}
