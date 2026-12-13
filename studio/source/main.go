package main

import (
	"crypto/rand"
	"embed"
	"encoding/hex"
	"fmt"
	"io"
	"io/fs"
	"net"
	"net/http"
	"os"
	"sync"
	"time"
)

//go:embed web/*
var assets embed.FS

type report [12]byte
type device interface {
	write(report) bool
	close()
}
type bridge struct {
	grant  uint64
	buzz   [4]byte
	buzzAt time.Time
	sync.Mutex
	pad                              device
	client                           *player
	playerKey                        string
	armed, active, ended, background bool
	last, beat                       time.Time
}

func (b *bridge) neutral() {
	b.buzzAt = time.Time{}
	if b.active && b.pad != nil {
		if d, ok := b.pad.(*veyraPad); ok {
			d.link.send(nil)
		} else {
			b.pad.write(report{})
		}
	}
	b.active = false
}
func (b *bridge) stop() {
	b.neutral()
	b.grant++
	b.armed = false
	b.background = false
	if b.pad != nil {
		b.pad.close()
		b.pad = nil
	}
}
func (b *bridge) tick(now time.Time) {
	b.Lock()
	defer b.Unlock()
	if emergency() {
		b.stop()
		b.ended = true
	} else if b.pad != nil && now.Sub(b.beat) > 15*time.Second {
		b.stop()
		b.ended = true
	}
	if b.active && (now.Sub(b.last) > 300*time.Millisecond || !b.focusOK()) {
		b.neutral()
	}
}
func (b *bridge) api(w http.ResponseWriter, r *http.Request) {
	var p report
	if r.URL.Path == "/pad" {
		if r.ContentLength != 12 {
			http.Error(w, "size", 400)
			return
		}
		if _, err := io.ReadFull(r.Body, p[:]); err != nil {
			http.Error(w, "body", 400)
			return
		}
		p[1] &= 0xf3 // no Guide or reserved buttons
	}
	b.Lock()
	defer b.Unlock()
	b.beat = time.Now()
	if b.ended {
		fmt.Fprint(w, "end")
		return
	}
	switch r.URL.Path {
	case "/beat":
	case "/status":
		fmt.Fprint(w, b.status())
		return
	case "/prepare":
		if b.client == nil {
			text := "Xbox V2 ещё не ответил. Если в панели 🎮 уже зелёная точка, нажми «Отключить», затем «Подключиться к Xbox». Комнату оставь открытой."
			if playerFailed.Load() {
				text = "Не удалось подготовить модуль Xbox V2. Проверь доступ к временной папке Windows и перезапусти Veyra."
			}
			http.Error(w, text, 409)
			return
		}
		if !b.client.ready {
			http.Error(w, "Xbox V2 на связи. Ждём готовности ввода от консоли.", 409)
			return
		}
		if b.pad == nil {
			b.pad = &veyraPad{b.client}
		}
	case "/arm":
		if b.pad == nil {
			http.Error(w, "Сначала подключи приёмник.", 409)
			return
		}
		b.grant++
		b.armed = true
	case "/background-on", "/background-off":
		if !b.armed || b.pad == nil || b.client == nil || !b.client.ready {
			http.Error(w, "Сначала передай управление.", 409)
			return
		}
		b.background = r.URL.Path == "/background-on"
		if !b.focusOK() {
			b.neutral()
		}
	case "/pause":
		b.grant++
		b.armed = false
		b.background = false
		b.neutral()
	case "/stop":
		b.stop()
	case "/pad":
		if b.pad == nil {
			http.Error(w, "Сеанс Xbox V2 завершён. Подключи консоль заново.", 409)
			return
		}
		status := b.apply(p)
		if status == "lost" {
			http.Error(w, "Связь с приёмником потеряна.", 503)
			return
		}
		fmt.Fprint(w, status)
		return
	default:
		http.NotFound(w, r)
		return
	}
	fmt.Fprint(w, "ok")
}

var current *bridge
var startOnce sync.Once
var uiURL, playerPort, playerSecret string

func start() {
	portableWebView()
	l, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		return
	}
	addr := l.Addr().String()
	origin := "http://" + addr
	keys := make([]byte, 64)
	if _, err = rand.Read(keys); err != nil {
		l.Close()
		return
	}
	secret := hex.EncodeToString(keys[:32])
	playerSecret = hex.EncodeToString(keys[32:])
	_, playerPort, _ = net.SplitHostPort(addr)
	installPlayer(playerPort, playerSecret)
	uiURL = origin + "/#" + secret
	b := &bridge{beat: time.Now(), playerKey: playerSecret}
	current = b
	owner.Store(uint32(os.Getpid()))
	root, _ := fs.Sub(assets, "web")
	files := http.FileServer(http.FS(root))
	srv := http.Server{ReadTimeout: 3 * time.Second, WriteTimeout: 5 * time.Second, Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Frame-Options", "DENY")
		w.Header().Set("Referrer-Policy", "no-referrer")
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("Content-Security-Policy", "default-src 'self'; connect-src 'self' ws://"+addr+" wss://0.peerjs.com https://0.peerjs.com https://*.metered.live; media-src 'self' blob:; img-src 'self' blob:; frame-ancestors 'none'; object-src 'none'; base-uri 'none'")
		if r.Host == addr {
			if r.URL.Path == "/native6" {
				b.nativeSocket(w, r, origin, secret)
				return
			}
			if r.URL.Path == "/controllers" {
				localControllers(w, r, origin, secret)
				return
			}
			if r.URL.Path == "/sound" {
				soundSocket(w, r, origin, secret)
				return
			}
			if r.URL.Path == "/input" {
				b.inputSocket(w, r, origin, secret)
				return
			}
			if r.URL.Path == "/v2" {
				b.socket(w, r)
				return
			}
			if r.URL.Path == "/favicon.ico" {
				w.WriteHeader(204)
				return
			}
			if r.Method == "GET" {
				if r.URL.Path == "/native6.js" || r.URL.Path == "/quality.js" || r.URL.Path == "/friends.js" || r.URL.Path == "/pads.js" || r.URL.Path == "/database.js" || r.URL.Path == "/stereo.js" || r.URL.Path == "/panel.js" || r.URL.Path == "/app.js" || r.URL.Path == "/peerjs.min.js" {
					w.Header().Set("Content-Type", "text/javascript; charset=utf-8")
				}
				files.ServeHTTP(w, r)
				return
			}
			if r.Method == "POST" && r.Header.Get("Origin") == origin && r.Header.Get("X-VC") == secret {
				if r.URL.Path == "/xbox-eco" {
					xboxEco(w, r)
					return
				}
				if r.URL.Path == "/native-windows" {
					videoWindows(w)
					return
				}
				if r.URL.Path == "/native-preview" {
					previewNative(w, r)
					return
				}
				if r.URL.Path == "/friends-read" || r.URL.Path == "/friends-write" {
					contacts(w, r)
					return
				}
				if r.URL.Path == "/apps" {
					soundList(w)
					return
				}
				b.api(w, r)
				return
			}
		}
		http.Error(w, "Forbidden", 403)
	})}
	go func() {
		for now := range time.Tick(40 * time.Millisecond) {
			b.tick(now)
		}
	}()
	go func() { _ = srv.Serve(l) }()
}
func main() {}
