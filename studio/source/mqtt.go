// SPDX-License-Identifier: GPL-3.0-only
package main

import (
	"bufio"
	"context"
	"crypto/tls"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"sync"
	"sync/atomic"
	"time"

	"github.com/gorilla/websocket"
)

// 14.1: as much of MQTT 3.1.1 as a meeting needs: subscribe to a topic,
// publish to one, nothing stored on the server (QoS 0, a clean session).

const (
	mqttKeep    = 50 * time.Second // the server hears from us at least that often
	mqttMaxBody = 128 << 10
)

type mqttConn struct {
	rw     io.ReadWriteCloser
	wmu    sync.Mutex
	onMsg  func(topic string, data []byte)
	onSub  func(id uint16, ok bool)
	done   chan struct{}
	once   sync.Once
	err    atomic.Value // error
	lastIn atomic.Int64 // unix ms of the last byte from the server
	pinged atomic.Int64 // unix ms of a PING that has no answer yet
	nextID atomic.Uint32
}

var errMQTT = errors.New("mqtt: protocol")

func mqttString(s string) []byte {
	b := binary.BigEndian.AppendUint16(nil, uint16(len(s)))
	return append(b, s...)
}

func mqttPacket(head byte, body ...[]byte) []byte {
	n := 0
	for _, b := range body {
		n += len(b)
	}
	out := []byte{head}
	for x := n; ; {
		d := byte(x % 128)
		if x /= 128; x > 0 {
			d |= 0x80
		}
		out = append(out, d)
		if x == 0 {
			break
		}
	}
	for _, b := range body {
		out = append(out, b...)
	}
	return out
}

func readMQTT(r *bufio.Reader) (head byte, body []byte, err error) {
	if head, err = r.ReadByte(); err != nil {
		return
	}
	n, shift := 0, 0
	for {
		b, e := r.ReadByte()
		if e != nil {
			return 0, nil, e
		}
		n |= int(b&0x7f) << shift
		if b&0x80 == 0 {
			break
		}
		if shift += 7; shift > 21 {
			return 0, nil, errMQTT
		}
	}
	if n > mqttMaxBody {
		return 0, nil, errMQTT
	}
	body = make([]byte, n)
	_, err = io.ReadFull(r, body)
	return
}

// newMQTT greets the server over an open connection and waits for its answer.
func newMQTT(ctx context.Context, rw io.ReadWriteCloser, who *url.Userinfo, onMsg func(string, []byte), onSub func(uint16, bool)) (*mqttConn, error) {
	c := &mqttConn{rw: rw, onMsg: onMsg, onSub: onSub, done: make(chan struct{})}
	stop := context.AfterFunc(ctx, func() { rw.Close() })
	flags, login := byte(2), []byte(nil)
	if who != nil { // a server for everyone may still want the name everyone uses
		pass, _ := who.Password()
		flags, login = 0xC2, append(mqttString(who.Username()), mqttString(pass)...)
	}
	hello := mqttPacket(0x10, mqttString("MQTT"), []byte{4, flags}, binary.BigEndian.AppendUint16(nil, uint16(mqttKeep/time.Second)+30), mqttString(randomHex(10)), login)
	r := bufio.NewReader(rw)
	_, err := rw.Write(hello)
	var head byte
	var body []byte
	if err == nil {
		head, body, err = readMQTT(r)
	}
	if err == nil && (head != 0x20 || len(body) != 2) {
		err = errMQTT
	}
	if err == nil && body[1] != 0 {
		err = fmt.Errorf("mqtt: refused %d", body[1])
	}
	if !stop() || err != nil {
		rw.Close()
		if err == nil || ctx.Err() != nil {
			err = context.Cause(ctx)
		}
		return nil, err
	}
	c.lastIn.Store(time.Now().UnixMilli())
	go c.read(r)
	return c, nil
}

func (c *mqttConn) read(r *bufio.Reader) {
	defer guard("mqtt")
	for {
		head, body, err := readMQTT(r)
		if err != nil {
			c.fail(err)
			return
		}
		c.lastIn.Store(time.Now().UnixMilli())
		c.pinged.Store(0)
		switch head >> 4 {
		case 3: // PUBLISH
			if len(body) < 2 {
				c.fail(errMQTT)
				return
			}
			n := int(binary.BigEndian.Uint16(body))
			if len(body) < 2+n {
				c.fail(errMQTT)
				return
			}
			topic, data := string(body[2:2+n]), body[2+n:]
			if qos := head >> 1 & 3; qos > 0 { // never asked for, but legal
				if len(data) < 2 {
					c.fail(errMQTT)
					return
				}
				if qos == 1 {
					c.write(mqttPacket(0x40, data[:2]))
				}
				data = data[2:]
			}
			if head&1 == 0 { // a retained message is somebody's leftover
				c.onMsg(topic, data)
			}
		case 9: // SUBACK
			if len(body) >= 3 {
				c.onSub(binary.BigEndian.Uint16(body), body[2] < 3)
			}
		}
	}
}

func (c *mqttConn) write(b []byte) error {
	c.wmu.Lock()
	defer c.wmu.Unlock()
	if d, ok := c.rw.(interface{ SetWriteDeadline(time.Time) error }); ok {
		d.SetWriteDeadline(time.Now().Add(5 * time.Second))
	}
	_, err := c.rw.Write(b)
	if err != nil {
		c.fail(err)
	}
	return err
}

func (c *mqttConn) newID() uint16 { return uint16(c.nextID.Add(1)%65535 + 1) }

func (c *mqttConn) subscribe(id uint16, topic string) error {
	return c.write(mqttPacket(0x82, []byte{byte(id >> 8), byte(id)}, mqttString(topic), []byte{0}))
}

func (c *mqttConn) unsubscribe(topic string) {
	id := c.newID()
	c.write(mqttPacket(0xA2, []byte{byte(id >> 8), byte(id)}, mqttString(topic)))
}

func (c *mqttConn) publish(topic string, data []byte) error {
	return c.write(mqttPacket(0x30, mqttString(topic), data))
}

// ping asks the server for a sign of life; stale says when it owes one.
func (c *mqttConn) ping() {
	c.pinged.CompareAndSwap(0, time.Now().UnixMilli())
	c.write([]byte{0xC0, 0})
}

func (c *mqttConn) stale(after time.Duration) bool {
	p := c.pinged.Load()
	return p != 0 && time.Since(time.UnixMilli(p)) > after
}

func (c *mqttConn) fail(err error) {
	c.once.Do(func() {
		c.err.Store(fmt.Errorf("%w", err))
		close(c.done)
		c.rw.Close()
	})
}

func (c *mqttConn) close() {
	c.wmu.Lock()
	if d, ok := c.rw.(interface{ SetWriteDeadline(time.Time) error }); ok {
		d.SetWriteDeadline(time.Now().Add(time.Second))
	}
	c.rw.Write([]byte{0xE0, 0})
	c.wmu.Unlock()
	c.fail(net.ErrClosed)
}

// ---- the ways to a server --------------------------------------------------------

// wsStream reads the binary messages of a WebSocket as one stream.
type wsStream struct {
	ws *websocket.Conn
	r  io.Reader
}

func (s *wsStream) Read(b []byte) (int, error) {
	for {
		if s.r == nil {
			_, r, err := s.ws.NextReader()
			if err != nil {
				return 0, err
			}
			s.r = r
		}
		n, err := s.r.Read(b)
		if err == io.EOF {
			s.r = nil
			if n == 0 {
				continue
			}
			err = nil
		}
		return n, err
	}
}
func (s *wsStream) Write(b []byte) (int, error) {
	return len(b), s.ws.WriteMessage(websocket.BinaryMessage, b)
}
func (s *wsStream) SetWriteDeadline(t time.Time) error { return s.ws.SetWriteDeadline(t) }
func (s *wsStream) Close() error                       { return s.ws.Close() }

// A resumed TLS session spares the certificates: a few kilobytes less from a
// server whose traffic a provider cuts off after the first sixteen.
var meetTLS = &tls.Config{MinVersion: tls.VersionTLS12, ClientSessionCache: tls.NewLRUClientSessionCache(32)}

// openMQTT connects to wss://, ws://, tls:// or tcp://host:port.
func openMQTT(ctx context.Context, addr string) (io.ReadWriteCloser, *url.Userinfo, error) {
	u, err := url.Parse(addr)
	if err != nil {
		return nil, nil, err
	}
	who := u.User
	u.User = nil
	rw, err := openStream(ctx, u)
	return rw, who, err
}

func openStream(ctx context.Context, u *url.URL) (io.ReadWriteCloser, error) {
	switch u.Scheme {
	case "ws", "wss":
		d := websocket.Dialer{HandshakeTimeout: 10 * time.Second, Proxy: peerProxy, Subprotocols: []string{"mqtt"}, TLSClientConfig: meetTLS}
		ws, resp, err := d.DialContext(ctx, u.String(), http.Header{"User-Agent": {peerUserAgent}})
		if err != nil {
			if errors.Is(err, websocket.ErrBadHandshake) && resp != nil {
				return nil, newPeerHTTPError(resp)
			}
			return nil, err
		}
		ws.SetReadLimit(mqttMaxBody + 1024)
		return &wsStream{ws: ws}, nil
	case "tls", "tcp":
		// A PC that must use a proxy gets nothing past it.
		probe, _ := http.NewRequest("GET", "https://"+u.Host, nil)
		if p, _ := peerProxy(probe); p != nil {
			return nil, errors.New("only through the proxy")
		}
		nd := &net.Dialer{Timeout: 8 * time.Second}
		c, err := nd.DialContext(ctx, "tcp", u.Host)
		if err != nil || u.Scheme == "tcp" {
			return c, err
		}
		conf := meetTLS.Clone()
		conf.ServerName = u.Hostname()
		tc := tls.Client(c, conf)
		if err := tc.HandshakeContext(ctx); err != nil {
			c.Close()
			return nil, err
		}
		return tc, nil
	}
	return nil, errors.New("mqtt: " + u.Scheme)
}
