package main

import (
	"net/http"
	"strconv"
	"sync"
	"sync/atomic"
	"time"

	"github.com/gorilla/websocket"
)

var owner atomic.Uint32

// player is the authorized Xbox V2 player connection (transport of the xboxV2 backend).
type player struct {
	wmu   sync.Mutex // one writer at a time: states from the queue, the slot from /prepare
	conn  *websocket.Conn
	queue *padQueue
	done  chan struct{}
	ready bool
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
	p := &player{conn: c, queue: newPadQueue(), done: make(chan struct{})}
	b.client = p
	b.Unlock()
	defer func() {
		b.Lock()
		defer b.Unlock()
		if b.client == p {
			if _, v2 := b.pad.(*xboxV2); v2 || b.pad == nil {
				b.stop()
			}
			b.client = nil
			close(p.done)
		}
	}()
	go p.queue.drain(p.done, func(data []byte) error {
		p.wmu.Lock()
		defer p.wmu.Unlock()
		c.SetWriteDeadline(time.Now().Add(250 * time.Millisecond))
		if err := c.WriteMessage(websocket.BinaryMessage, data); err != nil {
			c.Close()
			return err
		}
		return nil
	})
	for {
		c.SetReadDeadline(time.Now().Add(8 * time.Second))
		kind, msg, err = c.ReadMessage()
		if err == nil && kind == websocket.BinaryMessage && len(msg) == 4 {
			b.Lock()
			if b.client == p {
				b.feedback([4]byte(msg))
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
			if _, v2 := b.pad.(*xboxV2); !p.ready && v2 {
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
	if o := b.oberon; o != nil {
		switch {
		case o.ready():
			return "ready"
		case o.connected():
			return "loading"
		}
		return "launched"
	}
	if b.client == nil {
		return "launched"
	}
	if !b.client.ready {
		return "loading"
	}
	return "ready"
}

// sendSlot tells the V2 adapter which console gamepad the guest drives
// (10.1, experimental above 0: the owner's own pad keeps gamepad 0).
func (p *player) sendSlot(slot int) {
	p.wmu.Lock()
	defer p.wmu.Unlock()
	p.conn.SetWriteDeadline(time.Now().Add(250 * time.Millisecond))
	_ = p.conn.WriteMessage(websocket.TextMessage, []byte("slot "+strconv.Itoa(slot)))
}
