// SPDX-License-Identifier: GPL-3.0-only
package main

// 13.1: Tailscale. Two PCs in one tailnet reach each other at addresses in
// 100.64.0.0/10 (IPv4) and fd7a:115c:a1e0::/48 (IPv6) on Tailscale's own
// network adapter. Pion gathers every adapter, and ICE already ranks a pair
// of host candidates above a pair found through STUN, so with Tailscale on
// both PCs the tailnet usually wins by itself; the Diagnostics now names it.
// The «Tailscale» network choice goes further: every connection of the
// session (meeting, gamepad, video, sound) uses only the tailnet addresses
// and no STUN, so the stream never leaves the tailnet. The meeting server
// still introduces the PCs, as with the other choices.

import (
	"net"

	rtc "github.com/pion/webrtc/v4"
)

var (
	tailnet4 = &net.IPNet{IP: net.IPv4(100, 64, 0, 0).To4(), Mask: net.CIDRMask(10, 32)}
	tailnet6 = &net.IPNet{IP: net.ParseIP("fd7a:115c:a1e0::"), Mask: net.CIDRMask(48, 128)}
)

func isTailscaleIP(ip net.IP) bool {
	return ip != nil && (tailnet4.Contains(ip) || tailnet6.Contains(ip))
}

func isTailscaleAddr(a string) bool { return isTailscaleIP(net.ParseIP(a)) }

// tailscaleHere: this PC has a tailnet address (Tailscale is on).
var tailscaleHere = func() bool {
	addrs, err := net.InterfaceAddrs()
	if err != nil {
		return false
	}
	for _, a := range addrs {
		if n, ok := a.(*net.IPNet); ok && isTailscaleIP(n.IP) {
			return true
		}
	}
	return false
}

// hostOnly: the route needs no STUN (a LAN, or the tailnet).
func hostOnly(route string) bool { return route == "lan" || route == "tailscale" }

// applyRoute limits one connection to the tailnet. 13.2: the choice travels
// with the session's settings into each of its connections, reconnects
// included; a process-wide flag was shared by the owner and guest roles.
func applyRoute(se *rtc.SettingEngine, tailscale bool) {
	if tailscale {
		se.SetIPFilter(isTailscaleIP)
	}
}

// validRoute keeps a route the panel sent, else auto.
func validRoute(r string) string {
	switch r {
	case "lan", "turn", "tailscale":
		return r
	}
	return "auto"
}

const noTailscale = "На этом ПК не найден Tailscale. Включите Tailscale или выберите другую сеть."
