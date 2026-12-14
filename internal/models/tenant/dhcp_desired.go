package tenant

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"net/netip"
	"slices"
)

// DHCPDesired is what one DHCP server should serve: structured, so the agent
// renders the Kea config itself and keeps host details (socket paths, hook
// directory) local.
//
// The digest covers this value and nothing else. A change to how the agent
// renders it is picked up because an agent upgrade restarts the agent, and a
// restarted agent has applied nothing.
type DHCPDesired struct {
	NetworkID string `json:"network_id" format:"uuid"`
	Bridge    string `json:"bridge" doc:"The host bridge Kea listens on."`
	// MACPrefix is set only when the network filters on it, and is what the
	// pools and network boot are restricted to.
	MACPrefix        string              `json:"mac_prefix,omitempty" doc:"When set, pools and network boot answer only clients whose MAC starts with these three octets."`
	ServerIdentifier string              `json:"server_identifier,omitempty"`
	NextServer       string              `json:"next_server,omitempty"`
	BootFile         string              `json:"boot_file,omitempty" doc:"Offered to UEFI x86-64 clients; only ever set on a guarded network."`
	Subnets          []DHCPDesiredSubnet `json:"subnets"`
}

type DHCPDesiredSubnet struct {
	ID            int                      `json:"id" doc:"Kea's subnet id. Never reused within the network."`
	CIDR          string                   `json:"cidr"`
	Gateway       string                   `json:"gateway,omitempty"`
	DNSServers    []string                 `json:"dns_servers"`
	LeaseSeconds  int                      `json:"lease_seconds"`
	RenewSeconds  int                      `json:"renew_seconds"`
	RebindSeconds int                      `json:"rebind_seconds"`
	Pools         []DHCPDesiredPool        `json:"pools"`
	Reservations  []DHCPDesiredReservation `json:"reservations"`
}

type DHCPDesiredPool struct {
	First string `json:"first"`
	Last  string `json:"last"`
}

type DHCPDesiredReservation struct {
	IP  string `json:"ip"`
	MAC string `json:"mac"`
}

// ErrDHCPOff is returned for a server on a network with DHCP turned off, which
// validation forbids and which is therefore never served.
var ErrDHCPOff = errors.New("DHCP is off on this network")

// BuildDHCPDesired is what s should serve on n. n must be loaded with its
// blocks, their addresses and DHCP subnets, and its DHCP service.
//
// Pools and network boot are left out unless the network is guarded — MAC
// filter on, or the segment declared isolated. Validation already refuses
// them otherwise; this is the second lock, so a row that got past the first
// one is never handed to Kea on a provider's shared segment.
func BuildDHCPDesired(n *IPNetwork, s *DHCPServer) (*DHCPDesired, error) {
	d := n.DHCP
	if d == nil {
		return nil, ErrDHCPOff
	}
	guarded := n.guarded()
	out := &DHCPDesired{
		NetworkID:        n.ID.String(),
		Bridge:           pick(s.Bridge, d.Bridge),
		ServerIdentifier: pick(s.ServerIdentifier, d.ServerIdentifier),
		NextServer:       pick(s.NextServer, d.NextServer),
		Subnets:          []DHCPDesiredSubnet{},
	}
	if d.MACFilter {
		out.MACPrefix = n.MACPrefix
	}
	if guarded && d.BootFile != "" {
		out.BootFile = d.BootFile
	}
	for i := range n.Blocks {
		b := &n.Blocks[i]
		if b.DHCP == nil {
			continue
		}
		renew, rebind := DHCPTimers(b.DHCP.LeaseSeconds)
		sub := DHCPDesiredSubnet{
			ID: b.DHCP.KeaID, CIDR: b.CIDR, Gateway: b.Gateway,
			DNSServers:   append([]string{}, b.DHCP.DNSServers...),
			LeaseSeconds: b.DHCP.LeaseSeconds, RenewSeconds: renew, RebindSeconds: rebind,
			Pools: []DHCPDesiredPool{}, Reservations: []DHCPDesiredReservation{},
		}
		if guarded {
			for _, p := range b.DHCP.Pools {
				sub.Pools = append(sub.Pools, DHCPDesiredPool{First: p.First, Last: p.Last})
			}
		}
		for _, a := range b.Addresses {
			if a.Kind == IPKindDHCP && a.MAC != "" {
				sub.Reservations = append(sub.Reservations, DHCPDesiredReservation{IP: a.IP, MAC: a.MAC})
			}
		}
		out.Subnets = append(out.Subnets, sub)
	}
	out.sort()
	return out, nil
}

func pick(override, base string) string {
	if override != "" {
		return override
	}
	return base
}

// sort puts everything in address order, so the digest depends on what is
// served and not on the order rows came out of the database.
func (d *DHCPDesired) sort() {
	byAddr := func(a, b string) int {
		x, errX := netip.ParseAddr(a)
		y, errY := netip.ParseAddr(b)
		if errX != nil || errY != nil {
			switch {
			case a < b:
				return -1
			case a > b:
				return 1
			}
			return 0
		}
		return x.Compare(y)
	}
	slices.SortFunc(d.Subnets, func(a, b DHCPDesiredSubnet) int { return a.ID - b.ID })
	for i := range d.Subnets {
		s := &d.Subnets[i]
		slices.SortFunc(s.Pools, func(a, b DHCPDesiredPool) int { return byAddr(a.First, b.First) })
		slices.SortFunc(s.Reservations, func(a, b DHCPDesiredReservation) int { return byAddr(a.IP, b.IP) })
	}
}

// Digest identifies d's content.
func (d *DHCPDesired) Digest() string {
	raw, err := json.Marshal(d)
	if err != nil {
		// Every field is a string, int or slice of them.
		panic(err)
	}
	sum := sha256.Sum256(raw)
	return "sha256:" + hex.EncodeToString(sum[:])
}
