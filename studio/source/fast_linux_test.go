package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gorilla/websocket"
)

func TestLocalInputGrant(t *testing.T) {
	s := &spy{}
	b := &bridge{pad: s}
	const origin = "http://127.0.0.1:1234"
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { b.inputSocket(w, r, origin, "test") }))
	defer server.Close()
	url := "ws" + strings.TrimPrefix(server.URL, "http")
	open := func(from string) *websocket.Conn {
		c, _, err := websocket.DefaultDialer.Dial(url, http.Header{"Origin": []string{from}})
		if err != nil && from == origin {
			t.Fatal(err)
		}
		if c != nil {
			c.SetReadDeadline(time.Now().Add(2 * time.Second))
			t.Cleanup(func() { c.Close() })
		}
		return c
	}
	if open("https://example.org") != nil {
		t.Fatal("origin accepted")
	}
	send := func(c *websocket.Conn, typ int, request, expected string) {
		if err := c.WriteMessage(typ, []byte(request)); err != nil {
			t.Fatal(err)
		}
		_, out, err := c.ReadMessage()
		if expected == "" {
			if err == nil || !websocket.IsCloseError(err, websocket.CloseAbnormalClosure, websocket.CloseNormalClosure) {
				t.Fatalf("expected rejection, got %q %v", out, err)
			}
			return
		}
		if err != nil || string(out) != expected {
			t.Fatalf("expected %q, got %q %v", expected, out, err)
		}
	}
	cmd := func(path string) { b.api(httptest.NewRecorder(), httptest.NewRequest("POST", "/"+path, nil)) }
	send(open(origin), 1, "test", "")
	cmd("arm")
	send(open(origin), 1, "wrong", "")
	c := open(origin)
	send(c, 1, "test", "ready")
	packet := strings.Repeat("x", 12)
	send(c, 2, packet, "ok")
	cmd("pause")
	cmd("arm")
	send(c, 2, packet, "")
	c = open(origin)
	send(c, 1, "test", "ready")
	send(c, 2, "truncated", "")
	b.Lock()
	defer b.Unlock()
	if b.active || s.last != (report{}) {
		t.Fatal("stale input delivered")
	}
}
