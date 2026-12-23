package main

import (
	"crypto/rand"
	"encoding/hex"
	"io"
	"net"
	"net/http"
	"os"
	"sync"
	"time"
)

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
	hand                             handKeys // 14.2 (ask.go)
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

// give starts a new grant of control, takeBack ends it: buttons released,
// background permission gone. Caller holds b.
func (b *bridge) give() {
	b.grant++
	b.armed = true
	b.engine.reset()
	b.status8 = ""
	b.seenAt = time.Time{} // «Геймпад друга» starts empty
}
func (b *bridge) takeBack() {
	b.grant++
	b.armed, b.background = false, false
	b.neutral()
	b.engine.reset()
	b.status8 = ""
}

// setBackground lets the friend play while Veyra is not the active window. Caller holds b.
func (b *bridge) setBackground(on bool) bool {
	if !b.armed || b.pad == nil || !b.pad.ready() {
		return false
	}
	b.background = on
	if !b.focusOK() {
		b.neutral()
	}
	return true
}

// feedback forwards console rumble to the friend while the grant is live.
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
	reports, ok := b.engine.accept(src, pkt, now)
	if !ok {
		return "", false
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
	b.hand.poll(handChord(), askKey()) // before the lock: it takes the owner's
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

var current *bridge
var startOnce sync.Once
var playerPort, playerSecret string

func start() {
	portableWebView()
	l, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		return
	}
	addr := l.Addr().String()
	keys := make([]byte, 32)
	if _, err = rand.Read(keys); err != nil {
		l.Close()
		return
	}
	playerSecret = hex.EncodeToString(keys)
	_, playerPort, _ = net.SplitHostPort(addr)
	installPlayer(playerPort, playerSecret)
	bellHold() // 14.2: the bell near the clock is silent from now on (bell.go)
	go func() {
		defer guard("cleanup")
		bellBoot() // an old bell has to go before its files can
		if root, err := updateRoot(); err == nil {
			cleanupOld(root)
		}
	}()
	b := &bridge{beat: time.Now(), playerKey: playerSecret}
	current = b
	owner.Store(uint32(os.Getpid()))
	// 13.4: the old panel is gone. What is left is the socket of Veyra's Xbox V2
	// player (player.js), which proves itself with playerSecret.
	srv := http.Server{ReadTimeout: 3 * time.Second, WriteTimeout: 5 * time.Second, Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Host == addr && r.URL.Path == "/v2" {
			b.socket(w, r)
			return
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
