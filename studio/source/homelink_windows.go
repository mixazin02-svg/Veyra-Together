// SPDX-License-Identifier: GPL-3.0-only
package main

import (
	"context"
	"net"
	"strings"
	"syscall"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

var (
	iphlp      = syscall.NewLazyDLL("iphlpapi.dll")
	icmpCreate = iphlp.NewProc("IcmpCreateFile")
	icmpSend   = iphlp.NewProc("IcmpSendEcho")
	icmpClose  = iphlp.NewProc("IcmpCloseHandle")

	wlanapi   = syscall.NewLazyDLL("wlanapi.dll") // not on every Windows
	wlanOpen  = wlanapi.NewProc("WlanOpenHandle")
	wlanClose = wlanapi.NewProc("WlanCloseHandle")
	wlanEnum  = wlanapi.NewProc("WlanEnumInterfaces")
	wlanSet   = wlanapi.NewProc("WlanSetInterface")
	wlanFree  = wlanapi.NewProc("WlanFreeMemory")
)

const (
	ifCable = 6  // IF_TYPE_ETHERNET_CSMACD
	ifWifi  = 71 // IF_TYPE_IEEE80211

	wlanStreaming = 3 // wlan_intf_opcode_media_streaming_mode
	wlanConnected = 1 // wlan_interface_state_connected
)

// homeRouter finds the router of the connection Windows prefers: a real card
// with an IPv4 gateway. A VPN's card is no way to the router.
func homeRouter(skip func(name string) bool) (ip [4]byte, via string, ok bool) {
	size := uint32(16 << 10)
	var buf []byte
	for range 4 {
		buf = make([]byte, size)
		err := windows.GetAdaptersAddresses(windows.AF_INET, windows.GAA_FLAG_INCLUDE_GATEWAYS|windows.GAA_FLAG_SKIP_ANYCAST|windows.GAA_FLAG_SKIP_MULTICAST|windows.GAA_FLAG_SKIP_DNS_SERVER, 0, (*windows.IpAdapterAddresses)(unsafe.Pointer(&buf[0])), &size)
		if err == nil {
			break
		}
		if err != windows.ERROR_BUFFER_OVERFLOW {
			return
		}
		buf = nil
	}
	if buf == nil {
		return
	}
	best := ^uint32(0)
	for a := (*windows.IpAdapterAddresses)(unsafe.Pointer(&buf[0])); a != nil; a = a.Next {
		if a.OperStatus != windows.IfOperStatusUp || (a.IfType != ifCable && a.IfType != ifWifi) || a.Ipv4Metric >= best {
			continue
		}
		if skip(windows.UTF16PtrToString(a.Description)) {
			continue
		}
		for g := a.FirstGatewayAddress; g != nil; g = g.Next {
			if v4 := g.Address.IP().To4(); v4 != nil && !v4.Equal(net.IPv4zero) {
				copy(ip[:], v4)
				best, ok = a.Ipv4Metric, true
				if via = "cable"; a.IfType == ifWifi {
					via = "wifi"
				}
				break
			}
		}
	}
	return
}

// madeUp: a card that exists in software only.
func madeUp(name string) bool {
	name = strings.ToLower(name)
	for _, w := range []string{"virtual", "tap-", "vpn", "hyper-v", "vmware", "wintun", "wireguard", "tailscale", "radmin", "hamachi"} {
		if strings.Contains(name, w) {
			return true
		}
	}
	return false
}

// askRouter sends one echo and returns how long the answer took, -1 without one.
func askRouter(h uintptr, ip [4]byte) float64 {
	data := [32]byte{'V', 'T'}
	var reply [256]byte
	from := time.Now()
	n, _, _ := icmpSend.Call(h, uintptr(*(*uint32)(unsafe.Pointer(&ip[0]))), uintptr(unsafe.Pointer(&data[0])), uintptr(len(data)), 0, uintptr(unsafe.Pointer(&reply[0])), uintptr(len(reply)), uintptr(homeWait/time.Millisecond))
	took := time.Since(from)
	if n == 0 || *(*uint32)(unsafe.Pointer(&reply[4])) != 0 { // ICMP_ECHO_REPLY.Status
		return -1
	}
	return float64(took.Microseconds()) / 1000
}

// homeRun asks the router until ctx ends, and keeps the Wi-Fi quiet meanwhile.
func homeRun(ctx context.Context, link *homeLink) {
	defer quietWifi()()
	h, _, _ := icmpCreate.Call()
	if h == 0 || h == ^uintptr(0) {
		logEvent("home: no ICMP")
		return
	}
	defer icmpClose.Call(h)
	var ip [4]byte
	var looked time.Time
	via := ""
	tick := time.NewTicker(homeEvery)
	defer tick.Stop()
	for {
		if time.Since(looked) > 30*time.Second { // another network, a cable plugged in
			looked = time.Now()
			now, by, ok := homeRouter(madeUp)
			if !ok {
				by = ""
			}
			if now != ip || by != via {
				ip, via = now, by
				link.reset(via)
				logEvent("home: router over %q", via)
			}
		}
		if via != "" {
			link.add(askRouter(h, ip), time.Now())
		}
		select {
		case <-ctx.Done():
			return
		case <-tick.C:
		}
	}
}

// quietWifi asks the Wi-Fi card for its streaming mode while a game runs:
// Windows then stops looking for other networks, which on many cards takes the
// radio away from the connection for a tenth of a second and more. Any program
// may ask; the mode ends when the last one takes it back or the card reconnects.
func quietWifi() (loud func()) {
	loud = func() {}
	if wlanSet.Find() != nil {
		return
	}
	var version uint32
	var h uintptr
	if e, _, _ := wlanOpen.Call(2, 0, uintptr(unsafe.Pointer(&version)), uintptr(unsafe.Pointer(&h))); e != 0 {
		return
	}
	var cards []windows.GUID
	var list *struct {
		n, index uint32
		card     [1]struct {
			id    windows.GUID
			name  [256]uint16
			state uint32
		}
	}
	if e, _, _ := wlanEnum.Call(h, 0, uintptr(unsafe.Pointer(&list))); e == 0 && list != nil {
		for _, c := range unsafe.Slice(&list.card[0], min(list.n, 16)) {
			if c.state == wlanConnected {
				cards = append(cards, c.id)
			}
		}
		wlanFree.Call(uintptr(unsafe.Pointer(list)))
	}
	set := func(on int32) (done int) {
		for i := range cards {
			v := on
			if e, _, _ := wlanSet.Call(h, uintptr(unsafe.Pointer(&cards[i])), wlanStreaming, unsafe.Sizeof(v), uintptr(unsafe.Pointer(&v)), 0); e == 0 {
				done++
			}
		}
		return done
	}
	if len(cards) > 0 {
		logEvent("home: Wi-Fi streaming mode on %d of %d cards", set(1), len(cards))
	}
	return func() {
		set(0)
		wlanClose.Call(h, 0)
	}
}
