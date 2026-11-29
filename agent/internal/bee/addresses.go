package bee

import (
	"net"
	"net/netip"
	"sort"
	"strings"
)

// Interfaces whose addresses are never how the control plane reaches this host:
// overlay tunnels, container networks, and the per-guest devices Proxmox
// creates (tap, firewall bridges and veth pairs). Their addresses would only
// add dead ends to SSH fallback and false matches to machine identity.
var skippedInterfacePrefixes = []string{
	"tailscale", "zt", "wg", "docker", "br-", "veth", "tap", "fwbr", "fwpr", "fwln", "cni", "flannel",
}

// hostAddresses lists the global IPv4 and IPv6 addresses on this host's own
// interfaces, IPv4 first and each family sorted, so the report is stable from
// one heartbeat to the next.
//
// Global means routable: loopback, link-local and multicast are dropped, and so
// is the CGNAT range Tailscale hands out (100.64.0.0/10), which is an overlay
// address even on an interface that is not named for it. Private ranges
// (10/8, 172.16/12, 192.168/16, ULA) are kept: a management network is often
// exactly that.
func hostAddresses() []string {
	ifaces, err := net.Interfaces()
	if err != nil {
		return nil
	}
	return filterAddresses(ifaces, func(i net.Interface) ([]net.Addr, error) { return i.Addrs() })
}

var cgnat = netip.MustParsePrefix("100.64.0.0/10")

func filterAddresses(ifaces []net.Interface, addrs func(net.Interface) ([]net.Addr, error)) []string {
	seen := map[netip.Addr]bool{}
	var v4, v6 []netip.Addr
	for _, i := range ifaces {
		if i.Flags&net.FlagUp == 0 || i.Flags&net.FlagLoopback != 0 || skippedInterface(i.Name) {
			continue
		}
		as, err := addrs(i)
		if err != nil {
			continue
		}
		for _, a := range as {
			ipnet, ok := a.(*net.IPNet)
			if !ok {
				continue
			}
			ip, ok := netip.AddrFromSlice(ipnet.IP)
			if !ok {
				continue
			}
			ip = ip.Unmap()
			if !ip.IsGlobalUnicast() || cgnat.Contains(ip) || seen[ip] {
				continue
			}
			seen[ip] = true
			if ip.Is4() {
				v4 = append(v4, ip)
			} else {
				v6 = append(v6, ip)
			}
		}
	}
	sort.Slice(v4, func(a, b int) bool { return v4[a].Less(v4[b]) })
	sort.Slice(v6, func(a, b int) bool { return v6[a].Less(v6[b]) })
	out := make([]string, 0, len(v4)+len(v6))
	for _, ip := range append(v4, v6...) {
		out = append(out, ip.String())
	}
	return out
}

func skippedInterface(name string) bool {
	for _, p := range skippedInterfacePrefixes {
		if strings.HasPrefix(name, p) {
			return true
		}
	}
	return false
}
