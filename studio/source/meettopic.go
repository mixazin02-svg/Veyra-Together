// SPDX-License-Identifier: GPL-3.0-only
package main

import (
	"bytes"
	"compress/flate"
	"crypto/cipher"
	"crypto/ed25519"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"io"
	"regexp"
	"strings"
	"sync"

	"golang.org/x/crypto/chacha20poly1305"
	"golang.org/x/crypto/scrypt"
)

// 14.1: two PCs meet through public servers that belong to nobody here
// (meet.go). Those servers and everyone who listens there see random names
// and sealed bytes: the name of a topic and its key both come from the id of
// the meeting point, and only who knows the id finds the one and has the
// other. The ids are the ones PeerJS used: a room code, the room of two
// friends (from their common key), the inbox of a friend code.
//
// A room code has six digits and an inbox comes from an eight-letter code:
// few enough to try them all. Their secrets go through scrypt, so each try
// costs a tenth of a second and 32 MB instead of nothing, and a room lives
// for minutes. The number both players compare still guards the game itself.

type meetTopic struct {
	name string             // on an MQTT broker
	aead cipher.AEAD        // what is sealed for this meeting point
	sign ed25519.PrivateKey // who may write to it in the DHT (dht.go)
}

var (
	weakMeetID = regexp.MustCompile(`^(vc10-\d{6}|vci-[0-9a-f]+)$`)
	topicsLock sync.Mutex
	topics     = map[string]*meetTopic{}
)

func topicOf(id string) *meetTopic {
	topicsLock.Lock()
	defer topicsLock.Unlock()
	if t := topics[id]; t != nil {
		return t
	}
	var master []byte
	if weakMeetID.MatchString(id) {
		master, _ = scrypt.Key([]byte(id), []byte("veyra-together meeting point 1"), 1<<15, 8, 1, 32)
	} else {
		sum := sha256.Sum256([]byte("veyra-together meeting point 1:" + id))
		master = sum[:]
	}
	sub := func(what string) []byte {
		m := hmac.New(sha256.New, master)
		m.Write([]byte(what))
		return m.Sum(nil)
	}
	aead, err := chacha20poly1305.NewX(sub("seal"))
	if err != nil {
		panic(err) // the key has 32 bytes
	}
	t := &meetTopic{name: hex.EncodeToString(sub("topic")[:16]), aead: aead, sign: ed25519.NewKeyFromSeed(sub("dht"))}
	if len(topics) > 256 {
		topics = map[string]*meetTopic{}
	}
	topics[id] = t
	return t
}

// The words of a connection offer, so a short message packs well.
var meetWords = []byte(strings.Join([]string{
	`a=setup:active`, `a=sctp-port:5000`, `a=max-message-size:`, `a=ice-ufrag:`, `a=ice-pwd:`, `a=mid:0`, `a=sendrecv`,
	`a=msid-semantic:WMS *`, `a=extmap-allow-mixed`, `a=group:BUNDLE 0`, `t=0 0`, `s=-`, `o=- `, `v=0`, `a=ice-lite`,
	` tcp 1671430143 `, ` typ relay raddr `, ` typ srflx raddr 0.0.0.0 rport `, ` typ host`, ` udp 2130706431 `, ` udp 1694498815 `,
	`"candidate":{"candidate":"candidate:`, `","sdpMid":"","sdpMLineIndex":0,"usernameFragment":null},"type":"data","connectionId":"dc_`,
	`{"sdp":{"type":"answer","sdp":"v=0\r\no=- `, `{"sdp":{"type":"offer","sdp":"v=0\r\no=- `,
	` IN IP4 0.0.0.0\r\ns=-\r\nt=0 0\r\na=msid-semantic:WMS *\r\na=fingerprint:sha-256 `,
	`\r\na=extmap-allow-mixed\r\na=group:BUNDLE 0\r\nm=application 9 UDP/DTLS/SCTP webrtc-datachannel\r\nc=IN IP4 0.0.0.0\r\na=setup:actpass\r\na=mid:0\r\na=sendrecv\r\na=sctp-port:5000\r\na=max-message-size:1073741823\r\na=ice-ufrag:`,
	`"},"type":"data","connectionId":"dc_`, `","label":"vc10","reliable":true,"serialization":"json"}`,
	`{"i":"`, `","s":"vcg10-`, `","t":"CANDIDATE","p":`, `","t":"ANSWER","p":`, `","t":"OFFER","p":`,
}, ""))

const meetPlainMax = 64 << 10

var errMeetSeal = errors.New("meet: not for us")

func (t *meetTopic) seal(plain []byte) []byte {
	var b bytes.Buffer
	w, _ := flate.NewWriterDict(&b, flate.BestCompression, meetWords)
	w.Write(plain)
	w.Close()
	nonce := make([]byte, chacha20poly1305.NonceSizeX, chacha20poly1305.NonceSizeX+b.Len()+chacha20poly1305.Overhead)
	rand.Read(nonce)
	return t.aead.Seal(nonce, nonce, b.Bytes(), []byte(t.name))
}

func (t *meetTopic) open(box []byte) ([]byte, error) {
	if len(box) < chacha20poly1305.NonceSizeX+chacha20poly1305.Overhead {
		return nil, errMeetSeal
	}
	n := chacha20poly1305.NonceSizeX
	packed, err := t.aead.Open(nil, box[:n], box[n:], []byte(t.name))
	if err != nil {
		return nil, errMeetSeal
	}
	r := flate.NewReaderDict(bytes.NewReader(packed), meetWords)
	plain, err := io.ReadAll(io.LimitReader(r, meetPlainMax+1))
	if err != nil || len(plain) > meetPlainMax {
		return nil, errMeetSeal
	}
	return plain, nil
}
