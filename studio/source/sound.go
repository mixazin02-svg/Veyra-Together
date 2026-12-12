package main

import (
	"encoding/json"
	"github.com/gorilla/websocket"
	"net/http"
	"time"
)

type soundApp struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

func soundList(w http.ResponseWriter) {
	apps, err := listApps()
	if err != nil {
		http.Error(w, err.Error(), 503)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(apps)
}

func soundSocket(w http.ResponseWriter, r *http.Request, origin, secret string) {
	up := websocket.Upgrader{HandshakeTimeout: 2 * time.Second, CheckOrigin: func(req *http.Request) bool { return req.Header.Get("Origin") == origin }}
	ws, err := up.Upgrade(w, r, nil)
	if err != nil {
		return
	}
	defer ws.Close()
	ws.SetReadLimit(128)
	ws.SetReadDeadline(time.Now().Add(3 * time.Second))
	kind, msg, err := ws.ReadMessage()
	if err != nil || kind != 1 || string(msg) != secret {
		return
	}
	kind, msg, err = ws.ReadMessage()
	if err != nil || kind != 1 || len(msg) == 0 {
		return
	}
	ws.SetReadDeadline(time.Time{})
	done := make(chan struct{})
	go func() { defer close(done); ws.ReadMessage() }()
	write := func(kind int, v []byte) error {
		ws.SetWriteDeadline(time.Now().Add(time.Second))
		return ws.WriteMessage(kind, v)
	}
	emit := func(pcm []byte) error {
		if pcm == nil {
			return write(1, []byte("ready"))
		}
		return write(2, pcm)
	}
	if err = captureApp(string(msg), done, emit); err != nil {
		write(1, []byte(err.Error()))
	}
}
