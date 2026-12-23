// SPDX-License-Identifier: GPL-3.0-only
package main

import (
	"context"
	"errors"
	"math/rand/v2"
	"sync"
	"sync/atomic"
	"time"
)

// 14.1: one connection to each public MQTT server for the whole program, kept
// while anything here listens. Every server is tried on several doors at
// once; the one that opened first is tried first the next time.

type mqttBroker struct {
	name  string // for the check and the report
	doors []string

	mu      sync.Mutex
	subs    map[string][]*mqttSub
	acks    map[uint16]string // SUBSCRIBE id → topic
	ready   map[string]bool   // topics the server confirmed
	conn    *mqttConn
	running bool
	idle    time.Time // since when nobody listens
	wake    chan struct{}
	err     error
	took    time.Duration // how long the last connection took to open
	door    string        // where it opened
	lastBad time.Time
}

type mqttSub struct{ fn func([]byte) }

// Public servers for everyone, each with no account. Two PCs meet as soon as
// one of them answers both. The bytes there are sealed (meettopic.go).
var publicBrokers = []*mqttBroker{
	{name: "EMQX", doors: []string{"wss://broker.emqx.io:8084/mqtt", "tls://broker.emqx.io:8883", "tcp://broker.emqx.io:1883"}},
	{name: "HiveMQ", doors: []string{"wss://broker.hivemq.com:8884/mqtt", "tls://broker.hivemq.com:8883", "tcp://broker.hivemq.com:1883"}},
	{name: "Mosquitto", doors: []string{"tls://test.mosquitto.org:8886", "tcp://test.mosquitto.org:1883", "wss://test.mosquitto.org:8081/mqtt"}},
	{name: "shiftr.io", doors: []string{"wss://public:public@public.cloud.shiftr.io", "tls://public:public@public.cloud.shiftr.io:8883", "tcp://public:public@public.cloud.shiftr.io:1883"}},
}

// meetServers are the servers in use; none in the tests.
var meetServers = func() *atomic.Pointer[[]*mqttBroker] {
	p := &atomic.Pointer[[]*mqttBroker]{}
	p.Store(&publicBrokers)
	return p
}()

var mqttLinger = 20 * time.Second // a connection nobody uses stays this long

func (b *mqttBroker) listen(topic string, fn func([]byte)) (stop func()) {
	s := &mqttSub{fn}
	b.mu.Lock()
	if b.subs == nil {
		b.subs, b.acks, b.ready, b.wake = map[string][]*mqttSub{}, map[uint16]string{}, map[string]bool{}, make(chan struct{}, 1)
	}
	b.subs[topic] = append(b.subs[topic], s)
	conn, first := b.conn, len(b.subs[topic]) == 1
	if !b.running {
		b.running = true
		go b.run()
	}
	b.mu.Unlock()
	if conn != nil && first {
		b.ask(conn, topic)
	}
	return func() {
		b.mu.Lock()
		list := b.subs[topic]
		for i := range list {
			if list[i] == s {
				list = append(list[:i:i], list[i+1:]...)
				break
			}
		}
		var conn *mqttConn
		if len(list) == 0 {
			delete(b.subs, topic)
			delete(b.ready, topic)
			conn = b.conn
		} else {
			b.subs[topic] = list
		}
		if len(b.subs) == 0 {
			b.idle = time.Now()
		}
		b.mu.Unlock()
		if conn != nil {
			conn.unsubscribe(topic)
		}
	}
}

func (b *mqttBroker) ask(c *mqttConn, topic string) {
	id := c.newID()
	b.mu.Lock()
	b.acks[id] = topic
	b.mu.Unlock()
	c.subscribe(id, topic)
}

// publish sends to a topic; false when the server is not connected now.
func (b *mqttBroker) publish(topic string, data []byte) bool {
	b.mu.Lock()
	c := b.conn
	b.mu.Unlock()
	return c != nil && c.publish(topic, data) == nil
}

// hears: the server delivers this topic to us.
func (b *mqttBroker) hears(topic string) bool {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.conn != nil && b.ready[topic]
}

// doubt asks the server for a sign of life when a message got no answer: a
// connection a provider froze looks open for minutes.
func (b *mqttBroker) doubt() {
	b.mu.Lock()
	c := b.conn
	b.mu.Unlock()
	if c != nil && time.Since(time.UnixMilli(c.lastIn.Load())) > 1500*time.Millisecond {
		go c.ping()
	}
}

// hurry tries a server that did not answer again now, not after the pause.
func (b *mqttBroker) hurry() {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.conn == nil && b.wake != nil && time.Since(b.lastBad) > 2*time.Second {
		select {
		case b.wake <- struct{}{}:
		default:
		}
	}
}

func (b *mqttBroker) state() (up bool, door string, took time.Duration, err error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.conn != nil, b.door, b.took, b.err
}

func (b *mqttBroker) run() {
	defer guard("mqtt-broker")
	pause := 2 * time.Second
	for {
		c, err := b.open()
		if err == nil {
			started := time.Now()
			err = b.serve(c)
			if time.Since(started) > 10*time.Second {
				pause = 300 * time.Millisecond // it worked: back at once
			}
		}
		b.mu.Lock()
		b.conn, b.ready, b.acks = nil, map[string]bool{}, map[uint16]string{}
		if len(b.subs) == 0 {
			b.running = false
			b.mu.Unlock()
			return
		}
		b.err, b.lastBad = err, time.Now()
		b.mu.Unlock()
		select {
		case <-time.After(pause + rand.N(pause/2)):
			pause = min(max(pause*2, 2*time.Second), 2*time.Minute)
		case <-b.wake:
			pause = 2 * time.Second
		}
	}
}

func (b *mqttBroker) onMsg(topic string, data []byte) {
	b.mu.Lock()
	list := append([]*mqttSub(nil), b.subs[topic]...)
	b.mu.Unlock()
	for _, s := range list {
		s.fn(data)
	}
}

func (b *mqttBroker) onSub(id uint16, ok bool) {
	b.mu.Lock()
	defer b.mu.Unlock()
	if t, was := b.acks[id]; was {
		delete(b.acks, id)
		if ok && len(b.subs[t]) > 0 {
			b.ready[t] = true
		}
	}
}

// open knocks on the doors one after the other, a second and a half apart,
// and takes the first that lets us in.
func (b *mqttBroker) open() (*mqttConn, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 12*time.Second)
	defer cancel()
	type result struct {
		c    *mqttConn
		door string
		err  error
	}
	b.mu.Lock()
	doors := append([]string(nil), b.doors...)
	for i, d := range doors {
		if d == b.door {
			doors[0], doors[i] = doors[i], doors[0]
		}
	}
	b.mu.Unlock()
	got := make(chan result, len(doors))
	start := time.Now()
	for i, d := range doors {
		go func() {
			defer guard("mqtt-door")
			select {
			case <-time.After(time.Duration(i) * 1500 * time.Millisecond):
			case <-ctx.Done():
				got <- result{nil, d, ctx.Err()}
				return
			}
			rw, who, err := openMQTT(ctx, d)
			if err != nil {
				got <- result{nil, d, err}
				return
			}
			c, err := newMQTT(ctx, rw, who, b.onMsg, b.onSub)
			got <- result{c, d, err}
		}()
	}
	var first error
	for i := range doors {
		r := <-got
		if r.err != nil {
			if first == nil || r.door == doors[0] {
				first = r.err
			}
			continue
		}
		cancel()
		go func(n int) { // who comes late is sent home
			for ; n > 0; n-- {
				if l := <-got; l.c != nil {
					l.c.close()
				}
			}
		}(len(doors) - i - 1)
		b.mu.Lock()
		b.door, b.took, b.err = r.door, time.Since(start), nil
		b.mu.Unlock()
		return r.c, nil
	}
	return nil, first
}

var errMQTTStalled = errors.New("the server stopped answering")

func (b *mqttBroker) serve(c *mqttConn) error {
	b.mu.Lock()
	b.conn = c
	list := make([]string, 0, len(b.subs))
	for t := range b.subs {
		list = append(list, t)
	}
	b.mu.Unlock()
	for _, t := range list {
		b.ask(c, t)
	}
	tick := time.NewTicker(time.Second)
	defer tick.Stop()
	last := time.Now()
	for {
		select {
		case <-c.done:
			err, _ := c.err.Load().(error)
			return err
		case <-tick.C:
		}
		if c.stale(4 * time.Second) {
			c.fail(errMQTTStalled)
			continue
		}
		if time.Since(last) > mqttKeep {
			last = time.Now()
			c.ping()
		}
		b.mu.Lock()
		over := len(b.subs) == 0 && time.Since(b.idle) > mqttLinger
		b.mu.Unlock()
		if over {
			c.close()
			return nil
		}
	}
}
