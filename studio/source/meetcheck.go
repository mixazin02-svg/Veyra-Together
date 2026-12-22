// SPDX-License-Identifier: GPL-3.0-only
package main

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"fmt"
	"strings"
	"sync"
	"time"
)

// 14.1: which ways to meet (meet.go) work from this PC. Every way is tried
// for real: a message goes out and must come back.

type wayState struct {
	Name string
	OK   bool
	Took time.Duration
	How  string // the door that opened, or how many nodes
	Err  string
}

// 14.1: patient waits for every way to answer or give up; else the silent ones
// get three more seconds once a server answered.
func tryWays(ctx context.Context, patient bool) []wayState {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	var settle sync.Once
	var tries []func() wayState
	peer := func(name, base string) func() wayState {
		return func() wayState {
			start := time.Now()
			p, err := dialPeerAt(ctx, "vt-check-"+randomHex(8), base)
			if err != nil {
				return wayState{Name: name, Err: peerJSReason(err)}
			}
			p.close()
			return wayState{Name: name, OK: true, Took: time.Since(start)}
		}
	}
	tries = append(tries, peer("PeerJS", peerJSBase()))
	if b := backupServer(); b != "" && b != peerJSBase() {
		tries = append(tries, peer("свой сервер", b))
	}
	for _, b := range *meetServers.Load() {
		tries = append(tries, func() wayState { return tryBroker(ctx, b) })
	}
	if !meetNoDHT.Load() {
		tries = append(tries, func() wayState { return tryDHT(ctx) })
	}
	out := make([]wayState, len(tries))
	var wg sync.WaitGroup
	for i, f := range tries {
		wg.Add(1)
		go func() {
			defer wg.Done()
			defer guard("meet-check")
			out[i] = f()
			if out[i].OK && out[i].Name != "DHT" && !patient {
				settle.Do(func() { time.AfterFunc(3*time.Second, cancel) })
			}
		}()
	}
	wg.Wait()
	logEvent("meet: %s", waysLine(out))
	return out
}

func waysLine(list []wayState) string {
	var parts []string
	for _, w := range list {
		if w.OK {
			parts = append(parts, strings.TrimSpace(fmt.Sprintf("%s ok %d ms %s", w.Name, w.Took.Milliseconds(), w.How)))
		} else {
			parts = append(parts, w.Name+" no: "+w.Err)
		}
	}
	return strings.Join(parts, " · ")
}

func tryBroker(ctx context.Context, b *mqttBroker) wayState {
	start := time.Now()
	topic := "vt" + randomHex(15)
	word := []byte(randomHex(8))
	got := make(chan struct{}, 8)
	stop := b.listen(topic, func(data []byte) {
		if bytes.Equal(data, word) {
			select {
			case got <- struct{}{}:
			default:
			}
		}
	})
	defer stop()
	b.hurry()
	t := time.NewTicker(50 * time.Millisecond)
	defer t.Stop()
	var said time.Time
	for {
		select {
		case <-got:
			_, door, _, _ := b.state()
			how, _, _ := strings.Cut(door, ":")
			return wayState{Name: b.name, OK: true, Took: time.Since(start), How: how}
		case <-ctx.Done():
			_, _, _, err := b.state()
			if err == nil {
				err = ctx.Err()
			}
			return wayState{Name: b.name, Err: peerJSReason(err)}
		case <-t.C:
			if b.hears(topic) && time.Since(said) > time.Second {
				said = time.Now()
				b.publish(topic, word)
			}
		}
	}
}

func tryDHT(ctx context.Context) wayState {
	start := time.Now()
	bad := func(s string) wayState { return wayState{Name: "DHT", Err: s} }
	d := openDHT()
	if d == nil {
		return bad("нет сети")
	}
	t := topicOf("check-" + randomHex(16))
	word := []byte(randomHex(8))
	n, _, err := d.put(ctx, t.sign, "0", word)
	if err != nil {
		return bad("узлы не отвечают")
	}
	note, ok, _ := d.get(ctx, t.sign.Public().(ed25519.PublicKey), "0")
	if !ok || !bytes.Equal(note.v, word) {
		return bad("записи не возвращаются")
	}
	return wayState{Name: "DHT", OK: true, Took: time.Since(start), How: fmt.Sprintf("%d/%d", n, d.knows())}
}

// meetNow is the state of the ways for the report, without trying anything.
func meetNow() string {
	var parts []string
	peerSeen.mu.Lock()
	for n, name := range []string{"PeerJS", "own server"} {
		switch {
		case peerSeen.at[n].IsZero():
		case peerSeen.errs[n] == nil:
			parts = append(parts, name+" ok")
		default:
			parts = append(parts, name+" no: "+shortErr(peerSeen.errs[n]))
		}
	}
	peerSeen.mu.Unlock()
	for _, b := range *meetServers.Load() {
		up, door, took, err := b.state()
		switch {
		case up:
			parts = append(parts, fmt.Sprintf("%s ok %s %d ms", b.name, door, took.Milliseconds()))
		case err != nil:
			parts = append(parts, b.name+" no: "+shortErr(err))
		}
	}
	sharedDHTLock.Lock()
	d := sharedDHT
	sharedDHTLock.Unlock()
	if d != nil {
		parts = append(parts, fmt.Sprintf("DHT %d nodes", d.knows()))
	}
	if len(parts) == 0 {
		return "—"
	}
	return strings.Join(parts, " · ")
}
