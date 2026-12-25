// SPDX-License-Identifier: GPL-3.0-only
package main

import (
	"strings"
	"testing"
	"time"
)

func TestScreenWatch(t *testing.T) {
	w := &screenWatch{slow: map[string]int{}, most: map[string]time.Duration{}}
	if got := w.line(); got != "нет данных" {
		t.Fatal(got)
	}
	w.command([]byte(`{"op":"ui","draw":"software","window":"1536x816 at 1.25"}`))
	if got := w.line(); got != "software, 1536x816 at 1.25; остановок 0" {
		t.Fatal(got)
	}
	// a late timer of one frame is nothing, a PC that slept is not a stall
	for _, s := range []string{`{"stall":60}`, `{"stall":3600000}`, `{"stall":-5}`, `{"stall":"x"}`, `{`, ``} {
		w.command([]byte(s))
	}
	w.command([]byte(`{"stall":400}`))
	w.command([]byte(`{"stall":150}`))
	w.took("state", 3*time.Millisecond)
	w.took("friends", 90*time.Millisecond)
	w.took("friends", 60*time.Millisecond)
	want := "software, 1536x816 at 1.25; остановок 2 (дольше всего 400 мс, всего 550 мс); долгие ответы: friends ×2 до 90 мс"
	if got := w.line(); got != want {
		t.Fatalf("%s\nwant %s", got, want)
	}
	// whatever a screen says stays short in the report
	w.command([]byte(`{"draw":"` + strings.Repeat("x", 400) + `","window":"y"}`))
	if got := w.line(); got != want {
		t.Fatal(got)
	}
}

// every command of the screens passes the watch, "ui" is one of them
func TestScreenWatchCommands(t *testing.T) {
	if got := string(guest.command([]byte(`{"op":"ui","draw":"d3d11","window":"1x1 at 1"}`))); got != "{}" {
		t.Fatal(got)
	}
	if !strings.HasPrefix(screens.line(), "d3d11, 1x1 at 1") {
		t.Fatal(screens.line())
	}
}
