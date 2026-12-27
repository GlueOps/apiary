package tenant

import (
	"net/netip"
	"regexp"
	"slices"
	"strings"

	"github.com/google/uuid"
)

// DHCPLeaseSeconds are the lease times on offer. Short ones free a saturated
// block's addresses sooner; long ones let guests ride out a longer outage.
var DHCPLeaseSeconds = []int{900, 1800, 3600, 7200, 14400, 28800, 43200, 86400}

// DHCPDefaultLeaseSeconds is an hour.
const DHCPDefaultLeaseSeconds = 3600

// DHCPTimers are when a client renews with its own server, and when it starts
// asking any server. Capped so a long lease still fails over within half an hour.
func DHCPTimers(lease int) (renew, rebind int) {
	return min(lease/4, 900), min(lease/2, 1800)
}

var (
	dhcpBridgeRe = regexp.MustCompile(`^[A-Za-z][A-Za-z0-9_.-]{0,14}$`)
	dhcpBootRe   = regexp.MustCompile(`^[A-Za-z0-9._/-]{1,128}$`)
)

// guarded is whether a pool or network boot answers only machines that are ours.
func (n *IPNetwork) guarded() bool { return n.Isolated || (n.DHCP != nil && n.DHCP.MACFilter) }

func validateDHCP(n *IPNetwork) error {
	d := n.DHCP
	if d == nil {
		if len(n.DHCPServers) > 0 || slices.ContainsFunc(n.Blocks, func(b IPBlock) bool { return b.DHCP != nil }) {
			return ipInvalid("DHCP is off on %s, so it can have no DHCP servers or served blocks", n.Name)
		}
		return nil
	}
	if !dhcpBridgeRe.MatchString(d.Bridge) {
		return ipInvalid("%q is not a bridge name", d.Bridge)
	}
	if d.MACFilter && n.MACPrefix == "" {
		return ipInvalid("the MAC filter needs the network's MAC prefix to match")
	}
	if err := optionalIPv4("server identifier", d.ServerIdentifier); err != nil {
		return err
	}
	if err := optionalIPv4("next server", d.NextServer); err != nil {
		return err
	}
	if d.BootFile != "" {
		if !dhcpBootRe.MatchString(d.BootFile) {
			return ipInvalid("%q is not a boot file path", d.BootFile)
		}
		if d.NextServer == "" {
			return ipInvalid("network boot needs a next server to fetch the boot file from")
		}
		if !n.guarded() {
			return ipInvalid("network boot needs the MAC filter, or a segment confirmed as isolated: " +
				"on a shared one, somebody else's server could boot from it")
		}
	}
	if err := validateDHCPServers(n); err != nil {
		return err
	}
	for i := range n.Blocks {
		if n.Blocks[i].DHCP != nil {
			if err := validateDHCPSubnet(n, &n.Blocks[i]); err != nil {
				return err
			}
		}
	}
	return nil
}

func validateDHCPServers(n *IPNetwork) error {
	var primary, standby *DHCPServer
	for i := range n.DHCPServers {
		s := &n.DHCPServers[i]
		if s.Bridge != "" && !dhcpBridgeRe.MatchString(s.Bridge) {
			return ipInvalid("%q is not a bridge name", s.Bridge)
		}
		for what, v := range map[string]string{
			"server identifier": s.ServerIdentifier, "next server": s.NextServer, "HA address": s.HAAddress,
		} {
			if err := optionalIPv4(what, v); err != nil {
				return err
			}
		}
		switch {
		case s.Role == DHCPRolePrimary && primary == nil:
			primary = s
		case s.Role == DHCPRoleStandby && standby == nil:
			standby = s
		default:
			return ipInvalid("a network has one primary and at most one standby")
		}
	}
	if standby == nil {
		return nil
	}
	if primary == nil {
		return ipInvalid("a standby needs a primary")
	}
	if primary.HypervisorID == standby.HypervisorID {
		return ipInvalid("the primary and standby must be different hypervisors")
	}
	if primary.HAAddress == "" || standby.HAAddress == "" {
		return ipInvalid("both servers of a pair need an address to reach each other on")
	}
	if primary.HAAddress == standby.HAAddress {
		return ipInvalid("the two servers of a pair cannot share an HA address")
	}
	return nil
}

type ipSpan struct{ first, last netip.Addr }

func (s ipSpan) has(a netip.Addr) bool { return !a.Less(s.first) && !s.last.Less(a) }

func validateDHCPSubnet(n *IPNetwork, b *IPBlock) error {
	s := b.DHCP
	if !slices.Contains(DHCPLeaseSeconds, s.LeaseSeconds) {
		return ipInvalid("%s: lease time must be one of %v seconds", b.CIDR, DHCPLeaseSeconds)
	}
	if len(s.DNSServers) == 0 {
		return ipInvalid("%s: give at least one DNS server", b.CIDR)
	}
	for _, d := range s.DNSServers {
		if _, err := parseIPv4(d); err != nil {
			return ipInvalid("%s: DNS server: %s", b.CIDR, err)
		}
	}
	gw, err := blockUsable(b, "gateway", b.Gateway)
	if err != nil {
		return err
	}

	var spans []ipSpan
	for _, pool := range s.Pools {
		if !n.guarded() {
			return ipInvalid("a pool needs the MAC filter, or a segment confirmed as isolated: " +
				"on a shared one, it would lease addresses to somebody else's machines")
		}
		first, err := blockUsable(b, "pool start", pool.First)
		if err != nil {
			return err
		}
		last, err := blockUsable(b, "pool end", pool.Last)
		if err != nil {
			return err
		}
		span := ipSpan{first, last}
		if last.Less(first) {
			return ipInvalid("the pool %s to %s runs backwards", pool.First, pool.Last)
		}
		if span.has(gw) {
			return ipInvalid("the pool %s to %s includes the gateway", pool.First, pool.Last)
		}
		for _, o := range spans {
			if span.has(o.first) || o.has(span.first) {
				return ipInvalid("the pool %s to %s overlaps another", pool.First, pool.Last)
			}
		}
		spans = append(spans, span)
	}

	for _, a := range b.Addresses {
		ip, err := parseIPv4(a.IP)
		if err != nil {
			return err
		}
		if a.Kind != IPKindDHCP {
			// Kea checks a reservation inside a pool, but knows nothing of an
			// address configured on the machine itself, and would lease it.
			for _, sp := range spans {
				if sp.has(ip) {
					return ipInvalid("%s is %s, but a pool would lease it", a.IP, a.Kind)
				}
			}
			continue
		}
		if n.DHCP.MACFilter && !strings.HasPrefix(a.MAC, n.MACPrefix+":") {
			return ipInvalid("%s does not start with %s, so the MAC filter would ignore it", a.MAC, n.MACPrefix)
		}
	}
	return nil
}

// CheckDHCPPlacement checks the servers against where the machines are.
// hiveOf is the cluster each server's hypervisor is in, absent for none.
//
// A pair must share a cluster for now. Maintenance takes one node at a time
// only WITHIN a cluster, so a pair split across two could be rebooted at once.
func CheckDHCPPlacement(n *IPNetwork, hiveOf map[uuid.UUID]uuid.UUID) error {
	var homes []uuid.UUID
	for _, s := range n.DHCPServers {
		hive, ok := hiveOf[s.HypervisorID]
		attached := slices.ContainsFunc(n.Clusters, func(c IPNetworkCluster) bool { return c.HiveID == hive })
		if !ok || !attached {
			return ipInvalid("a DHCP server must be a hypervisor in a cluster attached to this network")
		}
		homes = append(homes, hive)
	}
	if len(homes) == 2 && homes[0] != homes[1] {
		return ipInvalid("both servers must be in the same cluster for now: maintenance in two " +
			"clusters could reboot both at once")
	}
	return nil
}

// IPWarnings is what is recorded but should not be left that way. hypervisors
// counts every one in the attached clusters.
func IPWarnings(n *IPNetwork, hypervisors int) []string {
	out := []string{}
	if n.DHCP == nil {
		return out
	}
	served := slices.ContainsFunc(n.Blocks, func(b IPBlock) bool { return b.DHCP != nil })
	if served && len(n.DHCPServers) == 0 {
		out = append(out, "No DHCP server is assigned.")
	}
	if len(n.DHCPServers) == 1 && hypervisors > 1 {
		out = append(out, "No DR DHCP server: more than one hypervisor, but only one runs Kea.")
	}
	if len(n.DHCPServers) == 2 && slices.ContainsFunc(n.Blocks, func(b IPBlock) bool {
		return b.DHCP != nil && b.DHCP.LeaseSeconds == 900
	}) {
		out = append(out, "15-minute leases may expire before the standby takes over from a failed primary on a quiet network.")
	}
	return out
}
