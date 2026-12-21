package main

import (
	"crypto/rand"
	"embed"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"net"
	"net/http"
	"os"
	"strings"
	"sync"
	"time"
)

//go:embed web/*
var assets embed.FS

type report [12]byte
type bridge struct {
	grant uint64
	sync.Mutex
	pad                              inputBackend
	client                           *player
	oberon                           *oberonLink
	slot                             int // console gamepad index for the guest
	engine                           inputEngine
	sink                             *hostSink
	playerKey                        string
	armed, active, ended, background bool
	last, beat                       time.Time
	status8                          string
	seen                             report
	seenAt                           time.Time
}

func (b *bridge) neutral() {
	if b.active && b.pad != nil {
		b.pad.neutral()
	}
	b.active = false
}
func (b *bridge) stop() {
	b.neutral()
	b.grant++
	b.armed = false
	b.background = false
	b.engine.reset()
	b.status8 = ""
	if b.pad != nil {
		b.pad.close()
		b.pad = nil
	}
}

// feedback forwards console rumble to the owner panel while the grant is live.
func (b *bridge) feedback(msg [4]byte) {
	if b.pad != nil && b.pad.ready() && b.armed && b.active && !b.ended && b.focusOK() && time.Since(b.last) < 300*time.Millisecond {
		b.sink.buzz(msg)
	}
}

// feed runs one guest packet through the engine and the backend. Caller holds b.
func (b *bridge) feed(src uint8, pkt []byte) (string, bool) {
	if !b.armed || b.ended || b.pad == nil {
		return "wait", true
	}
	now := time.Now()
	var reports []report
	if src == srcLegacy {
		if len(pkt) != len(report{}) {
			return "", false
		}
		reports = []report{report(pkt)}
	} else {
		var ok bool
		if reports, ok = b.engine.accept(src, pkt, now); !ok {
			return "", false
		}
	}
	status := b.status8
	for _, r := range reports {
		if status = b.apply(r); status == "lost" {
			break
		}
		b.seen, b.seenAt = r, now
	}
	if status != "" && status != b.status8 {
		b.status8 = status
		b.sink.state(status)
	}
	if status == "" {
		status = "ok"
	}
	return status, true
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
		if b.status8 == "ok" {
			b.status8 = "wait"
			b.sink.state("wait")
		}
	}
	if !b.seenAt.IsZero() {
		b.sink.show(b.seen)
		b.seenAt = time.Time{}
	}
}

// prepare picks the input backend for the console: Oberon when the owner
// turned it on, otherwise Xbox V2. Returns a message when not ready. Caller holds b.
func (b *bridge) prepare() string {
	if b.oberon != nil {
		if !b.oberon.ready() {
			return "Oberon на Xbox ещё не подключился к этому ПК. Открой Oberon на консоли и укажи адрес этого ПК."
		}
		if _, ok := b.pad.(*oberonPad); !ok {
			if b.pad != nil {
				b.stop()
			}
			b.pad = &oberonPad{b.oberon}
		}
		return ""
	}
	if b.client == nil {
		if playerFailed.Load() {
			return "Не удалось подготовить модуль Xbox V2. Проверь доступ к временной папке Windows и перезапусти Veyra."
		}
		return "Xbox V2 ещё не ответил. Если в панели 🎮 уже зелёная точка, нажми «Отключить», затем «Подключиться к Xbox». Комнату оставь открытой."
	}
	if !b.client.ready {
		return "Xbox V2 на связи. Ждём готовности ввода от консоли."
	}
	if _, ok := b.pad.(*xboxV2); !ok {
		if b.pad != nil {
			b.stop()
		}
		b.pad = &xboxV2{b.client}
	}
	b.client.sendSlot(b.slot)
	return ""
}

func (b *bridge) api(w http.ResponseWriter, r *http.Request) {
	var p []byte
	if r.URL.Path == "/pad" {
		if r.ContentLength != 12 && (r.ContentLength < packetV1 || r.ContentLength > packetV1+1+maxEdges*edgeSize) {
			http.Error(w, "size", 400)
			return
		}
		p = make([]byte, r.ContentLength)
		if _, err := io.ReadFull(r.Body, p); err != nil {
			http.Error(w, "body", 400)
			return
		}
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
		if msg := b.prepare(); msg != "" {
			http.Error(w, msg, 409)
			return
		}
	case "/arm":
		if b.pad == nil {
			http.Error(w, "Сначала подключи приёмник.", 409)
			return
		}
		b.grant++
		b.armed = true
		b.engine.reset()
		b.status8 = ""
	case "/background-on", "/background-off":
		if !b.armed || b.pad == nil || !b.pad.ready() {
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
		b.engine.reset()
		b.status8 = ""
	case "/stop":
		b.stop()
	case "/pad":
		if b.pad == nil {
			http.Error(w, "Сеанс Xbox V2 завершён. Подключи консоль заново.", 409)
			return
		}
		src := srcPanel
		if len(p) == 12 {
			src = srcLegacy
		}
		status, ok := b.feed(src, p)
		if !ok {
			http.Error(w, "packet", 400)
			return
		}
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
	if root, err := updateRoot(); err == nil {
		go func() {
			defer guard("cleanup")
			cleanupOld(root)
		}()
	}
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
			if r.URL.Path == "/fastpad" {
				b.fastSocket(w, r, origin, secret)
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
				// The Windows registry may map .js to anything; every script is JavaScript.
				if strings.HasSuffix(r.URL.Path, ".js") {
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
				if r.URL.Path == "/input-stats" {
					inputStatsAPI(w, r)
					return
				}
				if r.URL.Path == "/apps" {
					soundList(w)
					return
				}
				if r.URL.Path == "/xbox-slot" {
					body, _ := io.ReadAll(http.MaxBytesReader(w, r.Body, 64))
					var req struct{ Slot int }
					if json.Unmarshal(body, &req) != nil || req.Slot < 0 || req.Slot > 3 {
						http.Error(w, "slot", 400)
						return
					}
					b.Lock()
					b.setSlot(req.Slot)
					b.Unlock()
					fmt.Fprint(w, "ok")
					return
				}
				if r.URL.Path == "/oberon" {
					body, _ := io.ReadAll(http.MaxBytesReader(w, r.Body, 256))
					b.Lock()
					st := b.oberonAPI(body)
					b.Unlock()
					w.Header().Set("Content-Type", "application/json")
					json.NewEncoder(w).Encode(st)
					return
				}
				if b.assistRoutes(w, r) {
					return
				}
				b.api(w, r)
				return
			}
		}
		refuse(w, r)
	})}
	go func() {
		defer guard("tick")
		for now := range time.Tick(40 * time.Millisecond) {
			b.tick(now)
		}
	}()
	go func() { _ = srv.Serve(l) }()
}

// refuse answers 403. It reads a small body first: closing a connection with
// unread data resets it, and the caller then sees no answer at all.
func refuse(w http.ResponseWriter, r *http.Request) {
	io.Copy(io.Discard, io.LimitReader(r.Body, 4096))
	http.Error(w, "Forbidden", 403)
}

func main() {}
