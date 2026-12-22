package main

import (
	"context"
	"testing"
	"time"
)

// Two Pion peers in one process: the guest's SDL sample reaches the owner's
// backend over the native channel, and the echo yields an RTT sample.
func TestNativeInputPath(t *testing.T) {
	fastLoopback = true
	padLoop.Store(true) // the test plays the SDL3 thread
	defer func() { fastLoopback = false; padLoop.Store(false) }()
	stats.reset()
	rec := &recorder{}
	owner := &bridge{pad: rec, armed: true}
	// serve runs one side; the returned channels stand in for the session.
	serve := func(b *bridge, req fastRequest) (chan fastRequest, chan map[string]string, context.CancelFunc) {
		ctx, cancel := context.WithCancel(context.Background())
		t.Cleanup(cancel)
		in, out := make(chan fastRequest, 4), make(chan map[string]string, 16)
		go b.fastLink(ctx, req, func(v any) bool {
			if m, ok := v.(map[string]string); ok {
				out <- m
			}
			return true
		}, in)
		return in, out, cancel
	}
	read := func(out chan map[string]string, key string) string {
		end := time.After(15 * time.Second)
		for {
			select {
			case m := <-out:
				if m[key] != "" {
					return m[key]
				}
			case <-end:
				t.Fatal(key)
			}
		}
	}
	hIn, h, _ := serve(owner, fastRequest{Op: "host"})
	gIn, g, leave := serve(&bridge{}, fastRequest{Op: "guest", SDP: read(h, "sdp")})
	hIn <- fastRequest{Op: "answer", SDP: read(g, "sdp")}
	if read(h, "state") != "open" || read(g, "state") != "open" {
		t.Fatal("channel did not open")
	}
	gIn <- fastRequest{Op: "gate", On: true, Slot: 3, Rate: 1000}
	sender.setOverlay(state(8192, 0)) // keyboard B
	wait := func(cond func() bool, what string) {
		for end := time.Now().Add(5 * time.Second); time.Now().Before(end); time.Sleep(5 * time.Millisecond) {
			if cond() {
				return
			}
		}
		t.Fatal(what)
	}
	wait(func() bool { return sender.period() == time.Millisecond }, "gate")
	last := func() report {
		rec.mu.Lock()
		defer rec.mu.Unlock()
		if len(rec.all) == 0 {
			return report{}
		}
		return rec.all[len(rec.all)-1]
	}
	press := sdlState{Slot: 3, Buttons: 1}
	wait(func() bool {
		sender.step([]sdlState{press}, true, time.Now())
		return buttonsOf(last()) == 4096|8192
	}, "press over native channel")
	sender.setOverlay(report{})
	wait(func() bool {
		sender.step([]sdlState{{Slot: 3}}, true, time.Now())
		return buttonsOf(last()) == 0
	}, "release over native channel")
	wait(func() bool {
		sender.step([]sdlState{{Slot: 3}}, true, time.Now())
		stats.Lock()
		defer stats.Unlock()
		return stats.rtt.n > 0
	}, "echo RTT")
	leave()
	if read(h, "state") != "closed" {
		t.Fatal("owner did not see the guest leave")
	}
	if sender.active() {
		t.Fatal("sender still attached")
	}
	t.Log(stats.snapshot())
}
