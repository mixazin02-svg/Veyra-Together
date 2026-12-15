// SPDX-License-Identifier: GPL-3.0-only
package main

import (
	"bytes"
	"compress/zlib"
	"context"
	"encoding/base64"
	"errors"
	"io"
	"regexp"
	"strings"
	"time"

	rtc "github.com/pion/webrtc/v4"
)

// 10.3: the VC3 invitation without any server, in Qt. The text is the one
// the panel makes (app.js pack/unpack): KIND.ID.base64url(zlib(SDP)), so a
// Qt owner invites a panel guest and a Qt guest answers a panel owner.
//
//	owner → "VC3.<16 chars>.<offer>"   guest → "VR3.<same id>.<answer>"
//
// Both sides open the negotiated ordered channel "session" (id 0), which
// carries the same JSON messages as the "vc10" channel over PeerJS.

var (
	inviteID    = regexp.MustCompile(`^\w{16}$`)
	inviteBody  = regexp.MustCompile(`^[a-zA-Z0-9_-]+$`)
	sdpApp      = regexp.MustCompile(`(?m)^m=application `)
	sdpMedia    = regexp.MustCompile(`(?m)^m=(audio|video) `)
	sdpCand     = regexp.MustCompile(`(?m)^a=candidate:`)
	sdpCandLine = regexp.MustCompile(`(?m)^a=candidate:[^\r\n]+`)
	sdpCandDrop = regexp.MustCompile(`(?m)^a=(?:candidate:[^\r\n]+|end-of-candidates)\r?\n`)
	errInvite   = errors.New("invite")
)

func packInvite(kind, id, sdp string) string {
	var b bytes.Buffer
	w := zlib.NewWriter(&b)
	w.Write([]byte(sdp))
	w.Close()
	return kind + "." + id + "." + base64.RawURLEncoding.EncodeToString(b.Bytes())
}

func unpackInvite(code, kind string) (id, sdp string, err error) {
	clean := strings.Join(strings.Fields(code), "")
	parts := strings.Split(clean, ".")
	if clean == "" || len(clean) > 24000 || len(parts) != 3 || parts[0] != kind || !inviteID.MatchString(parts[1]) || !inviteBody.MatchString(parts[2]) {
		return "", "", errInvite
	}
	raw, err := base64.RawURLEncoding.DecodeString(strings.TrimRight(parts[2], "="))
	if err != nil {
		return "", "", errInvite
	}
	r, err := zlib.NewReader(bytes.NewReader(raw))
	if err != nil {
		return "", "", errInvite
	}
	text, err := io.ReadAll(io.LimitReader(r, 32001))
	if err != nil || len(text) > 32000 {
		return "", "", errInvite
	}
	s := string(text)
	if !strings.HasPrefix(s, "v=0") || !sdpApp.MatchString(s) || sdpMedia.MatchString(s) || !sdpCand.MatchString(s) {
		return "", "", errInvite
	}
	return parts[1], s, nil
}

// sessionChannel is the negotiated "session" channel of a VC3 connection.
func sessionChannel(pc *rtc.PeerConnection) (*rtc.DataChannel, error) {
	ordered, negotiated, id := true, true, uint16(0)
	return pc.CreateDataChannel("session", &rtc.DataChannelInit{Ordered: &ordered, Negotiated: &negotiated, ID: &id})
}

// gatherAll waits for every local candidate, at most 12 s as in the panel.
func gatherAll(ctx context.Context, pc *rtc.PeerConnection, relay bool) (string, error) {
	done := rtc.GatheringCompletePromise(pc)
	select {
	case <-done:
	case <-ctx.Done():
		return "", ctx.Err()
	case <-time.After(12 * time.Second):
	}
	sdp := pc.LocalDescription().SDP
	if !sdpCand.MatchString(sdp) {
		return "", errors.New("Нет ни одного сетевого адреса. Проверьте подключение к сети.")
	}
	if relay && !strings.Contains(sdp, " typ relay") {
		return "", errors.New("TURN не выдал адрес ретранслятора. Проверьте настройки TURN.")
	}
	return sdp, nil
}

// 10.4: one invitation. "VT4.<room code or 0>.VC3.<id>.<offer>" carries both
// ways to meet: the guest tries the room on the meeting server first (no
// answer needed) and falls back to the VC3 offer when the server fails.
// A bare VC3 text and six digits from older versions still work.
func makeInvitation(code, vc3 string) string {
	if code == "" {
		code = "0"
	}
	return "VT4." + code + "." + vc3
}

var errInvitation = errors.New("Вставьте приглашение целиком: от первой буквы до последнего символа.")

func parseInvitation(text string) (code, vc3 string, err error) {
	clean := strings.Join(strings.Fields(text), "")
	up := strings.ToUpper(clean)
	switch {
	case strings.HasPrefix(up, "VT4."):
		parts := strings.SplitN(clean, ".", 3)
		if len(parts) != 3 {
			return "", "", errInvitation
		}
		if parts[1] != "0" {
			if len(parts[1]) != 6 || strings.Trim(parts[1], "0123456789") != "" {
				return "", "", errInvitation
			}
			code = parts[1]
		}
		vc3 = parts[2]
	case strings.HasPrefix(up, "VC3"):
		vc3 = clean
	default:
		digits := strings.Map(func(r rune) rune {
			if r >= '0' && r <= '9' {
				return r
			}
			return -1
		}, clean)
		if len(digits) != 6 || len(clean) > 12 {
			return "", "", errInvitation
		}
		return digits, "", nil
	}
	if _, _, e := unpackInvite(vc3, "VC3"); e != nil {
		return "", "", errInvitation
	}
	return code, vc3, nil
}
