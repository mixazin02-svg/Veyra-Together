// SPDX-License-Identifier: GPL-3.0-only
package main

import (
	"net"
	"strings"
	"testing"
	"time"

	"github.com/pion/logging"
	"github.com/pion/transport/v5/vnet"
	rtc "github.com/pion/webrtc/v4"
)

func TestTailscaleAddresses(t *testing.T) {
	for a, want := range map[string]bool{
		"100.64.0.1": true, "100.127.255.254": true, "100.101.7.3": true,
		"100.63.255.255": false, "100.128.0.1": false, "192.168.1.5": false,
		"fd7a:115c:a1e0::1": true, "fd7a:115c:a1e1::1": false, "": false,
	} {
		if got := isTailscaleAddr(a); got != want {
			t.Errorf("%q: %v", a, got)
		}
	}
	for r, want := range map[string]string{"lan": "lan", "turn": "turn", "tailscale": "tailscale", "auto": "auto", "": "auto", "wan": "auto"} {
		if got := validRoute(r); got != want {
			t.Errorf("route %q → %q", r, got)
		}
	}
	if !hostOnly("tailscale") || !hostOnly("lan") || hostOnly("auto") || hostOnly("turn") {
		t.Fatal("hostOnly")
	}
	if guestICE(guestConfig{Route: "tailscale"}) != nil {
		t.Fatal("the tailnet needs no STUN")
	}
}

// tailnetCandidates gathers on a virtual network with the address ip, as the
// guest's video connection does, and returns the host candidates offered.
func tailnetCandidates(t *testing.T, ip string) []string {
	t.Helper()
	cidr := (&net.IPNet{IP: net.ParseIP(ip).Mask(net.CIDRMask(24, 32)), Mask: net.CIDRMask(24, 32)}).String()
	wan, err := vnet.NewRouter(&vnet.RouterConfig{CIDR: cidr, LoggerFactory: logging.NewDefaultLoggerFactory()})
	if err != nil {
		t.Fatal(err)
	}
	n, err := vnet.NewNet(&vnet.NetConfig{StaticIPs: []string{ip}})
	if err != nil {
		t.Fatal(err)
	}
	if err := wan.AddNet(n); err != nil {
		t.Fatal(err)
	}
	if err := wan.Start(); err != nil {
		t.Fatal(err)
	}
	defer wan.Stop()
	rtpGuestSettings = func(se *rtc.SettingEngine) {
		se.SetNet(n)
		se.SetNetworkTypes([]rtc.NetworkType{rtc.NetworkTypeUDP4})
	}
	defer func() { rtpGuestSettings = nil }()
	pc, err := rtpGuestWithConfig(false, rtc.Configuration{})
	if err != nil {
		t.Fatal(err)
	}
	defer pc.Close()
	if _, err := pc.CreateDataChannel("probe", nil); err != nil {
		t.Fatal(err)
	}
	offer, err := pc.CreateOffer(nil)
	if err != nil {
		t.Fatal(err)
	}
	done := rtc.GatheringCompletePromise(pc)
	if err := pc.SetLocalDescription(offer); err != nil {
		t.Fatal(err)
	}
	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatal("gathering")
	}
	var out []string
	for _, l := range strings.Split(pc.LocalDescription().SDP, "\n") {
		if strings.HasPrefix(l, "a=candidate:") {
			out = append(out, strings.TrimSpace(l))
		}
	}
	return out
}

// TestTailscaleOnly: with the «Tailscale» choice a connection offers only
// tailnet addresses; without it, any.
func TestTailscaleOnly(t *testing.T) {
	defer tailscaleOnly.Store(false)
	tailscaleOnly.Store(true)
	if c := tailnetCandidates(t, "10.0.0.2"); len(c) != 0 {
		t.Fatal("a LAN address offered on the tailnet route:", c)
	}
	if c := tailnetCandidates(t, "100.64.0.2"); len(c) == 0 || !strings.Contains(c[0], "100.64.0.2") {
		t.Fatal("the tailnet address not offered:", c)
	}
	tailscaleOnly.Store(false)
	if c := tailnetCandidates(t, "10.0.0.2"); len(c) == 0 {
		t.Fatal("no candidates without the choice")
	}
}
