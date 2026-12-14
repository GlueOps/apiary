// Package kea runs ISC Kea's DHCPv4 server for the one network this host is
// the primary DHCP server of: it renders kea-dhcp4.conf from the control
// plane's structured desired state, applies it without ever replacing a
// working config with a broken one, and reads back the leases.
//
// Single server only. A hot-standby pair needs Kea's HA hook, which comes
// later and will use the hook's own listener, not kea-ctrl-agent (deprecated
// in Kea 3.0, removed in 3.2).
package kea

import (
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/netip"
	"regexp"
	"strings"
)

// Desired is what the control plane says this host should serve.
type Desired struct {
	NetworkID        string
	Bridge           string
	MACPrefix        string // set only when pools and boot are MAC-filtered
	ServerIdentifier string
	NextServer       string
	BootFile         string
	Subnets          []Subnet
}

type Subnet struct {
	ID            int
	CIDR          string
	Gateway       string
	DNSServers    []string
	LeaseSeconds  int
	RenewSeconds  int
	RebindSeconds int
	Pools         []Pool
	Reservations  []Reservation
}

type Pool struct{ First, Last string }

type Reservation struct{ IP, MAC string }

const (
	// guestClass is the clients whose MAC starts with the network's prefix.
	guestClass = "apiary-guests"
	bootClass  = "apiary-uefi-boot"
	// sharedNetwork holds every served subnet: Kea picks a directly connected
	// client's subnet by the interface it arrived on, and this host usually has
	// no address inside the blocks it serves.
	sharedNetwork = "apiary"
	// leaseHook is the only hook loaded. Named, not pathed: Kea 2.6.3 and later
	// load hooks only from their own directory.
	leaseHook = "libdhcp_lease_cmds.so"
	// socketName is Kea's default, under /run/kea, which is the only place
	// Kea 2.6.3 and later accept one.
	socketName = "kea4-ctrl-socket"
)

var (
	bridgeRe    = regexp.MustCompile(`^[A-Za-z][A-Za-z0-9_.-]{0,14}$`)
	macPrefixRe = regexp.MustCompile(`^[0-9a-f]{2}(:[0-9a-f]{2}){2}$`)
	bootFileRe  = regexp.MustCompile(`^[A-Za-z0-9._/-]{1,128}$`)
)

// Marker is what apiary stamps into every config it writes, under
// Dhcp4.user-context.apiary. A config without it is not apiary's, and is
// never overwritten or stopped.
type Marker struct {
	NetworkID string `json:"network_id"`
	Digest    string `json:"digest"`
}

type (
	config struct {
		Dhcp4 dhcp4 `json:"Dhcp4"`
	}
	dhcp4 struct {
		UserContext      map[string]Marker `json:"user-context"`
		InterfacesConfig ifaces            `json:"interfaces-config"`
		ControlSocket    ctrlSocket        `json:"control-socket"`
		LeaseDatabase    leaseDB           `json:"lease-database"`
		HooksLibraries   []hook            `json:"hooks-libraries"`
		NextServer       string            `json:"next-server,omitempty"`
		ClientClasses    []class           `json:"client-classes,omitempty"`
		OptionData       []option          `json:"option-data,omitempty"`
		SharedNetworks   []shared          `json:"shared-networks"`
	}
	ifaces struct {
		Interfaces []string `json:"interfaces"`
		SocketType string   `json:"dhcp-socket-type"`
		RequireAll bool     `json:"service-sockets-require-all"`
	}
	ctrlSocket struct {
		Type string `json:"socket-type"`
		Name string `json:"socket-name"`
	}
	leaseDB struct {
		Type        string `json:"type"`
		LFCInterval int    `json:"lfc-interval"`
	}
	hook struct {
		Library string `json:"library"`
	}
	class struct {
		Name         string `json:"name"`
		Test         string `json:"test"`
		NextServer   string `json:"next-server,omitempty"`
		BootFileName string `json:"boot-file-name,omitempty"`
	}
	option struct {
		Name string `json:"name"`
		Data string `json:"data"`
	}
	shared struct {
		Name      string    `json:"name"`
		Interface string    `json:"interface"`
		Subnet4   []subnet4 `json:"subnet4"`
	}
	subnet4 struct {
		ID            int           `json:"id"`
		Subnet        string        `json:"subnet"`
		ValidLifetime int           `json:"valid-lifetime"`
		RenewTimer    int           `json:"renew-timer"`
		RebindTimer   int           `json:"rebind-timer"`
		OptionData    []option      `json:"option-data,omitempty"`
		Pools         []pool        `json:"pools"`
		Reservations  []reservation `json:"reservations"`
	}
	pool struct {
		Pool        string `json:"pool"`
		ClientClass string `json:"client-class,omitempty"`
	}
	reservation struct {
		HWAddress string `json:"hw-address"`
		IPAddress string `json:"ip-address"`
	}
)

// Render returns kea-dhcp4.conf for d, stamped with digest.
//
// Everything an operator typed is re-validated here, on the far side of the
// control plane's own checks, and only ever placed in the document through
// encoding/json. The one value that reaches a Kea expression, the MAC prefix,
// is turned into a hex literal only after it matches three hex octets
// exactly.
func Render(d Desired, digest string) ([]byte, error) {
	if !bridgeRe.MatchString(d.Bridge) {
		return nil, fmt.Errorf("%q is not a bridge name", d.Bridge)
	}
	c := config{Dhcp4: dhcp4{
		UserContext: map[string]Marker{"apiary": {NetworkID: d.NetworkID, Digest: digest}},
		InterfacesConfig: ifaces{
			Interfaces: []string{d.Bridge},
			// Raw, so Kea can answer a client that has no address yet on a
			// segment where this host's own address is in some other subnet.
			SocketType: "raw",
		},
		ControlSocket:  ctrlSocket{Type: "unix", Name: socketName},
		LeaseDatabase:  leaseDB{Type: "memfile", LFCInterval: 3600},
		HooksLibraries: []hook{{Library: leaseHook}},
		SharedNetworks: []shared{{Name: sharedNetwork, Interface: d.Bridge, Subnet4: []subnet4{}}},
	}}

	filtered := d.MACPrefix != ""
	if filtered {
		if !macPrefixRe.MatchString(d.MACPrefix) {
			return nil, fmt.Errorf("%q is not a three-octet MAC prefix", d.MACPrefix)
		}
		c.Dhcp4.ClientClasses = append(c.Dhcp4.ClientClasses, class{
			Name: guestClass,
			Test: "substring(pkt4.mac,0,3) == 0x" + strings.ReplaceAll(d.MACPrefix, ":", ""),
		})
	}
	if d.ServerIdentifier != "" {
		ip, err := ipv4(d.ServerIdentifier)
		if err != nil {
			return nil, fmt.Errorf("server identifier: %w", err)
		}
		c.Dhcp4.OptionData = append(c.Dhcp4.OptionData, option{Name: "dhcp-server-identifier", Data: ip})
	}
	if d.NextServer != "" {
		ip, err := ipv4(d.NextServer)
		if err != nil {
			return nil, fmt.Errorf("next server: %w", err)
		}
		c.Dhcp4.NextServer = ip
	}
	if d.BootFile != "" {
		if !bootFileRe.MatchString(d.BootFile) || c.Dhcp4.NextServer == "" {
			return nil, fmt.Errorf("%q is not a boot file this host will offer", d.BootFile)
		}
		// UEFI x86-64 (architecture types 7 and 9), and only our own guests
		// when the network filters on MAC.
		test := "(option[93].hex == 0x0007 or option[93].hex == 0x0009)"
		if filtered {
			test = "member('" + guestClass + "') and " + test
		}
		c.Dhcp4.ClientClasses = append(c.Dhcp4.ClientClasses, class{
			Name: bootClass, Test: test, NextServer: c.Dhcp4.NextServer, BootFileName: d.BootFile,
		})
	}

	for _, s := range d.Subnets {
		sub, err := renderSubnet(s, filtered)
		if err != nil {
			return nil, fmt.Errorf("subnet %s: %w", s.CIDR, err)
		}
		c.Dhcp4.SharedNetworks[0].Subnet4 = append(c.Dhcp4.SharedNetworks[0].Subnet4, sub)
	}
	return json.MarshalIndent(c, "", "  ")
}

func renderSubnet(s Subnet, filtered bool) (subnet4, error) {
	p, err := netip.ParsePrefix(s.CIDR)
	if err != nil || !p.Addr().Is4() || p != p.Masked() {
		return subnet4{}, fmt.Errorf("not an IPv4 network")
	}
	if s.ID <= 0 || s.LeaseSeconds <= 0 {
		return subnet4{}, fmt.Errorf("needs a subnet id and a lease time")
	}
	in := func(what, v string) (string, error) {
		ip, err := ipv4(v)
		if err == nil && !p.Contains(netip.MustParseAddr(ip)) {
			err = fmt.Errorf("%s is outside the subnet", ip)
		}
		if err != nil {
			return "", fmt.Errorf("%s: %w", what, err)
		}
		return ip, nil
	}
	out := subnet4{
		ID: s.ID, Subnet: p.String(), ValidLifetime: s.LeaseSeconds,
		RenewTimer: s.RenewSeconds, RebindTimer: s.RebindSeconds,
		Pools: []pool{}, Reservations: []reservation{},
	}
	if s.Gateway != "" {
		gw, err := in("gateway", s.Gateway)
		if err != nil {
			return subnet4{}, err
		}
		out.OptionData = append(out.OptionData, option{Name: "routers", Data: gw})
	}
	if len(s.DNSServers) > 0 {
		dns := make([]string, 0, len(s.DNSServers))
		for _, v := range s.DNSServers {
			ip, err := ipv4(v)
			if err != nil {
				return subnet4{}, fmt.Errorf("DNS server: %w", err)
			}
			dns = append(dns, ip)
		}
		out.OptionData = append(out.OptionData, option{Name: "domain-name-servers", Data: strings.Join(dns, ", ")})
	}
	for _, pl := range s.Pools {
		first, err := in("pool start", pl.First)
		if err != nil {
			return subnet4{}, err
		}
		last, err := in("pool end", pl.Last)
		if err != nil {
			return subnet4{}, err
		}
		if netip.MustParseAddr(last).Less(netip.MustParseAddr(first)) {
			return subnet4{}, fmt.Errorf("the pool %s to %s runs backwards", first, last)
		}
		np := pool{Pool: first + " - " + last}
		if filtered {
			np.ClientClass = guestClass
		}
		out.Pools = append(out.Pools, np)
	}
	for _, r := range s.Reservations {
		ip, err := in("reservation", r.IP)
		if err != nil {
			return subnet4{}, err
		}
		mac, err := hwAddr(r.MAC)
		if err != nil {
			return subnet4{}, fmt.Errorf("reservation %s: %w", ip, err)
		}
		out.Reservations = append(out.Reservations, reservation{HWAddress: mac, IPAddress: ip})
	}
	return out, nil
}

func ipv4(v string) (string, error) {
	ip, err := netip.ParseAddr(v)
	if err != nil || !ip.Is4() {
		return "", fmt.Errorf("%q is not an IPv4 address", v)
	}
	return ip.String(), nil
}

func hwAddr(v string) (string, error) {
	raw, err := hex.DecodeString(strings.ReplaceAll(strings.ToLower(v), ":", ""))
	if err != nil || len(raw) != 6 || strings.Count(v, ":") != 5 {
		return "", fmt.Errorf("%q is not a MAC address", v)
	}
	parts := make([]string, 6)
	for i, b := range raw {
		parts[i] = hex.EncodeToString([]byte{b})
	}
	return strings.Join(parts, ":"), nil
}
