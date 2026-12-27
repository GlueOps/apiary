package bee

import (
	"net"
	"reflect"
	"testing"
)

func ipnet(s string) net.Addr {
	ip, n, err := net.ParseCIDR(s)
	if err != nil {
		panic(err)
	}
	n.IP = ip
	return n
}

// A Proxmox host's interfaces as they look in practice: the bridge with its
// public v4 and v6, a private management network, Tailscale, a guest's tap and
// firewall bridge, and loopback.
func TestHostAddressesKeepsReachableOnesOnly(t *testing.T) {
	up := net.FlagUp
	ifaces := []net.Interface{
		{Name: "lo", Flags: up | net.FlagLoopback},
		{Name: "vmbr0", Flags: up},
		{Name: "vmbr1", Flags: up},
		{Name: "tailscale0", Flags: up},
		{Name: "tap100i0", Flags: up},
		{Name: "fwbr100i0", Flags: up},
		{Name: "eno2", Flags: 0}, // down
	}
	addrs := map[string][]net.Addr{
		"lo":         {ipnet("127.0.0.1/8"), ipnet("::1/128")},
		"vmbr0":      {ipnet("95.216.40.166/26"), ipnet("2a01:4f9:2a:1be0::2/64"), ipnet("fe80::1/64")},
		"vmbr1":      {ipnet("10.212.0.6/24")},
		"tailscale0": {ipnet("100.101.102.103/32"), ipnet("fd7a:115c:a1e0::1/128")},
		"tap100i0":   {ipnet("192.0.2.9/24")},
		"fwbr100i0":  {ipnet("192.0.2.10/24")},
		"eno2":       {ipnet("203.0.113.5/24")},
	}
	got := filterAddresses(ifaces, func(i net.Interface) ([]net.Addr, error) { return addrs[i.Name], nil })
	want := []string{"10.212.0.6", "95.216.40.166", "2a01:4f9:2a:1be0::2"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}
}

// The CGNAT range is an overlay address on any interface, not only a named one.
func TestHostAddressesDropsCGNATEverywhere(t *testing.T) {
	ifaces := []net.Interface{{Name: "eth0", Flags: net.FlagUp}}
	got := filterAddresses(ifaces, func(net.Interface) ([]net.Addr, error) {
		return []net.Addr{ipnet("100.64.1.2/10"), ipnet("198.51.100.7/24")}, nil
	})
	if !reflect.DeepEqual(got, []string{"198.51.100.7"}) {
		t.Fatalf("got %v", got)
	}
}
