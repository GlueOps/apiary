package tenant

import (
	"fmt"
	"net"
	"net/netip"
	"regexp"
	"strings"
)

// An IPInvalidError is something an operator typed that cannot be recorded or
// served. The message is written for them.
type IPInvalidError struct{ Msg string }

func (e *IPInvalidError) Error() string { return e.Msg }

func ipInvalid(format string, args ...any) error {
	return &IPInvalidError{Msg: fmt.Sprintf(format, args...)}
}

// ipNotPublic is every range that cannot be a public block. 192.0.2.0/24 and
// friends are left out: nothing breaks if one is recorded.
var ipNotPublic = func() []netip.Prefix {
	var out []netip.Prefix
	for _, s := range []string{
		"0.0.0.0/8", "10.0.0.0/8", "100.64.0.0/10", "127.0.0.0/8", "169.254.0.0/16",
		"172.16.0.0/12", "192.168.0.0/16", "224.0.0.0/3",
	} {
		out = append(out, netip.MustParsePrefix(s))
	}
	return out
}()

var macPrefixRe = regexp.MustCompile(`^[0-9a-f]{2}(:[0-9a-f]{2}){2}$`)

// NormalizeMAC returns a MAC as Kea writes it, or an error.
func NormalizeMAC(s string) (string, error) {
	m, err := net.ParseMAC(strings.TrimSpace(s))
	if err != nil || len(m) != 6 {
		return "", ipInvalid("%q is not a MAC address", s)
	}
	if m[0]&1 != 0 {
		return "", ipInvalid("%s is a multicast MAC address, which no network card may use", m)
	}
	return m.String(), nil
}

// MACFor derives the MAC for an address: the prefix, then the last two octets
// in decimal, three digits each. 203.0.113.36 under 02:aa:bb is
// 02:aa:bb:11:30:36, so the address can be read off the MAC.
func MACFor(prefix, ip string) (string, error) {
	a, err := parseIPv4(ip)
	if err != nil {
		return "", err
	}
	if !macPrefixRe.MatchString(prefix) {
		return "", ipInvalid("this network has no MAC prefix to generate from; set one, or give the MAC")
	}
	b := a.As4()
	d := fmt.Sprintf("%03d%03d", b[2], b[3])
	return prefix + ":" + d[0:2] + ":" + d[2:4] + ":" + d[4:6], nil
}

// IPRange lists the addresses from first to last, at most 1024 of them.
func IPRange(first, last string) ([]string, error) {
	a, err := parseIPv4(first)
	if err != nil {
		return nil, err
	}
	b, err := parseIPv4(last)
	if err != nil {
		return nil, err
	}
	if b.Less(a) {
		return nil, ipInvalid("the range %s to %s runs backwards", first, last)
	}
	var out []string
	for ; len(out) < 1024; a = a.Next() {
		out = append(out, a.String())
		if a == b {
			return out, nil
		}
	}
	return nil, ipInvalid("a range adds at most 1024 addresses at a time")
}

func parseIPv4(s string) (netip.Addr, error) {
	a, err := netip.ParseAddr(s)
	if err != nil || !a.Is4() {
		return netip.Addr{}, ipInvalid("%q is not an IPv4 address", s)
	}
	return a, nil
}

func optionalIPv4(what, s string) error {
	if s == "" {
		return nil
	}
	if _, err := parseIPv4(s); err != nil {
		return ipInvalid("%s: %s", what, err)
	}
	return nil
}

// ValidateIPNetwork checks a whole network, with everything in it loaded, DHCP
// included.
//
// The whole network rather than the piece being edited, because the rules that
// matter cross pieces: turning the MAC filter off is only wrong if a pool
// exists, and a static address is only wrong if a pool covers it.
func ValidateIPNetwork(n *IPNetwork) error {
	if n.Name == "" || len(n.Name) > 100 {
		return ipInvalid("a network needs a name of at most 100 characters")
	}
	if n.MACPrefix != "" {
		if !macPrefixRe.MatchString(n.MACPrefix) {
			return ipInvalid("a MAC prefix is three octets, such as 02:aa:bb")
		}
		if _, err := NormalizeMAC(n.MACPrefix + ":00:00:00"); err != nil {
			return err
		}
	}
	macs := map[string]string{}
	for i := range n.Blocks {
		b := &n.Blocks[i]
		if err := validateIPBlock(b); err != nil {
			return err
		}
		// Across the whole network: two addresses for one MAC leave which one a
		// machine gets to the order Kea happens to look, and leave an unknown
		// MAC on the wire traced to two places.
		for _, a := range b.Addresses {
			if a.MAC == "" {
				continue
			}
			if other, dup := macs[a.MAC]; dup {
				return ipInvalid("%s already belongs to %s; give %s a different MAC", a.MAC, other, a.IP)
			}
			macs[a.MAC] = a.IP
		}
	}
	return validateDHCP(n)
}

func validateIPBlock(b *IPBlock) error {
	p, err := netip.ParsePrefix(b.CIDR)
	if err != nil || !p.Addr().Is4() || p != p.Masked() {
		return ipInvalid("%q is not an IPv4 block; the first address should be the network's own, such as 203.0.113.0/24", b.CIDR)
	}
	if p.Bits() < 8 || p.Bits() > 30 {
		return ipInvalid("%s: a block must be between /8 and /30", b.CIDR)
	}
	for _, r := range ipNotPublic {
		if r.Overlaps(p) {
			return ipInvalid("%s is not a public block; private ranges are managed elsewhere", b.CIDR)
		}
	}
	if len(b.Description) > 500 {
		return ipInvalid("%s: a description is at most 500 characters", b.CIDR)
	}
	gw, err := blockUsable(b, "gateway", b.Gateway)
	if err != nil {
		return err
	}
	seen := map[netip.Addr]bool{}
	for _, a := range b.Addresses {
		ip, err := blockUsable(b, "address", a.IP)
		if err != nil {
			return err
		}
		if ip == gw {
			return ipInvalid("%s is the gateway", a.IP)
		}
		if seen[ip] {
			return ipInvalid("%s is listed twice", a.IP)
		}
		seen[ip] = true
		if len(a.AssignedTo) > 100 {
			return ipInvalid("%s: what it is assigned to is at most 100 characters", a.IP)
		}
		if err := validateIPAddress(b, a); err != nil {
			return err
		}
	}
	return nil
}

func validateIPAddress(b *IPBlock, a IPAddress) error {
	switch a.Kind {
	case IPKindDHCP:
		if b.DHCP == nil {
			return ipInvalid("%s is not served by DHCP; record %s as static or held, or serve the block", b.CIDR, a.IP)
		}
		if a.MAC == "" {
			return ipInvalid("%s: DHCP hands an address to a MAC, so give one", a.IP)
		}
	case IPKindStatic:
	case IPKindHeld:
		if a.MAC != "" {
			return ipInvalid("%s is held for later, so nothing has its MAC yet", a.IP)
		}
	default:
		return ipInvalid("%s: %q is not dhcp, static or held", a.IP, a.Kind)
	}
	if a.InUse && a.Kind != IPKindDHCP {
		return ipInvalid("%s: only a DHCP address is marked in use", a.IP)
	}
	if a.MAC == "" {
		return nil
	}
	mac, err := NormalizeMAC(a.MAC)
	if err != nil {
		return err
	}
	if mac != a.MAC {
		return ipInvalid("%s should be written %s", a.MAC, mac)
	}
	return nil
}

// blockUsable parses ip as an address a machine in b can have.
func blockUsable(b *IPBlock, what, ip string) (netip.Addr, error) {
	a, err := parseIPv4(ip)
	if err != nil {
		return a, err
	}
	p := netip.MustParsePrefix(b.CIDR)
	if !p.Contains(a) || a == p.Addr() || a == ipLast(p) {
		return a, ipInvalid("%s %s is not a usable address in %s", what, ip, b.CIDR)
	}
	return a, nil
}

func ipLast(p netip.Prefix) netip.Addr {
	b := p.Addr().As4()
	for i := p.Bits(); i < 32; i++ {
		b[i/8] |= 1 << (7 - i%8)
	}
	return netip.AddrFrom4(b)
}

func ipUint(a netip.Addr) uint32 {
	b := a.As4()
	return uint32(b[0])<<24 | uint32(b[1])<<16 | uint32(b[2])<<8 | uint32(b[3])
}

// IPOverlap returns two of these blocks that overlap. Public space is unique,
// so an overlap is always a mistake, whichever networks they are in.
func IPOverlap(cidrs []string) (a, b string, overlap bool) {
	for i := range cidrs {
		pi, err := netip.ParsePrefix(cidrs[i])
		if err != nil {
			continue
		}
		for _, o := range cidrs[i+1:] {
			if po, err := netip.ParsePrefix(o); err == nil && pi.Overlaps(po) {
				return cidrs[i], o, true
			}
		}
	}
	return "", "", false
}

// IPBlockUsage is how a block's usable addresses (all but its first and last)
// are spent. Every usable address is counted once, in the first of these that
// applies, so they add up to Usable.
type IPBlockUsage struct {
	Usable int

	Gateway int
	Static  int
	Held    int
	// DHCP addresses handed to a MAC, and how many of those a VM has.
	Reserved      int
	ReservedInUse int
	// Pool is what the pools could lease to anyone, not counting addresses
	// already listed. PoolLeased is how much of it the primary DHCP server
	// last reported as leased.
	Pool       int
	PoolLeased int

	Free int
}

// Used is what something has now, or could have at any moment.
func (u IPBlockUsage) Used() int { return u.Gateway + u.Static + u.ReservedInUse + u.PoolLeased }

// BlockUsage counts b, pools included when DHCP serves it. A malformed block
// counts as empty rather than failing: it is validated elsewhere.
func BlockUsage(b *IPBlock) IPBlockUsage {
	p, err := netip.ParsePrefix(b.CIDR)
	if err != nil || !p.Addr().Is4() || p.Bits() > 30 {
		return IPBlockUsage{}
	}
	first, last := ipUint(p.Masked().Addr())+1, ipUint(ipLast(p))-1
	inBlock := func(a netip.Addr) bool { v := ipUint(a); return a.Is4() && v >= first && v <= last }

	u := IPBlockUsage{Usable: int(last - first + 1)}
	listed := map[uint32]bool{}
	if gw, err := netip.ParseAddr(b.Gateway); err == nil && inBlock(gw) {
		u.Gateway, listed[ipUint(gw)] = 1, true
	}
	for _, a := range b.Addresses {
		ip, err := netip.ParseAddr(a.IP)
		if err != nil || !inBlock(ip) || listed[ipUint(ip)] {
			continue
		}
		listed[ipUint(ip)] = true
		switch a.Kind {
		case IPKindStatic:
			u.Static++
		case IPKindHeld:
			u.Held++
		case IPKindDHCP:
			u.Reserved++
			if a.InUse {
				u.ReservedInUse++
			}
		}
	}
	if b.DHCP != nil {
		for _, pool := range b.DHCP.Pools {
			lo, err1 := netip.ParseAddr(pool.First)
			hi, err2 := netip.ParseAddr(pool.Last)
			if err1 != nil || err2 != nil || !inBlock(lo) || !inBlock(hi) || hi.Less(lo) {
				continue
			}
			n := int(ipUint(hi) - ipUint(lo) + 1)
			for v := range listed {
				if v >= ipUint(lo) && v <= ipUint(hi) {
					n--
				}
			}
			u.Pool += n
			// A lease counts once, and only where nothing above already
			// counted its address: a reservation's lease is the reservation.
			for _, l := range b.Leases {
				ip, err := netip.ParseAddr(l.IP)
				if err != nil || l.State != DHCPLeaseAssigned || listed[ipUint(ip)] {
					continue
				}
				if v := ipUint(ip); v >= ipUint(lo) && v <= ipUint(hi) {
					listed[v] = true
					u.PoolLeased++
				}
			}
		}
	}
	u.Free = max(u.Usable-u.Gateway-u.Static-u.Held-u.Reserved-u.Pool, 0)
	return u
}
