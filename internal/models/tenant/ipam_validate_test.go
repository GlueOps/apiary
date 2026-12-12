package tenant

import (
	"strings"
	"testing"

	"github.com/google/uuid"
)

// A shared segment: DHCP reservations only, behind the MAC filter.
func sharedNetwork() *IPNetwork {
	return &IPNetwork{
		Name: "shared", MACPrefix: "02:aa:bb",
		DHCP: &DHCPService{Bridge: "vmbr_public", MACFilter: true},
		Blocks: []IPBlock{{
			CIDR: "203.0.113.0/24", Gateway: "203.0.113.1",
			DHCP: &DHCPSubnet{DNSServers: []string{"1.1.1.1", "8.8.8.8"}, LeaseSeconds: 3600},
			Addresses: []IPAddress{
				{IP: "203.0.113.35", Kind: IPKindStatic, AssignedTo: "firewall"},
				{IP: "203.0.113.36", Kind: IPKindDHCP, MAC: "02:aa:bb:11:30:36"},
			},
		}},
	}
}

// An isolated segment: a pool, network boot and a pair.
func isolatedNetwork() *IPNetwork {
	return &IPNetwork{
		Name: "isolated", Isolated: true,
		DHCP: &DHCPService{
			Bridge: "vmbr_public", ServerIdentifier: "198.51.100.2", NextServer: "198.51.100.2",
			BootFile: "debian-installer/amd64/bootnetx64.efi",
		},
		DHCPServers: []DHCPServer{
			{HypervisorID: uuid.New(), Role: DHCPRolePrimary, HAAddress: "10.0.0.2"},
			{HypervisorID: uuid.New(), Role: DHCPRoleStandby, HAAddress: "10.0.0.3"},
		},
		Blocks: []IPBlock{{
			CIDR: "198.51.100.0/24", Gateway: "198.51.100.1",
			DHCP: &DHCPSubnet{
				DNSServers: []string{"1.1.1.1"}, LeaseSeconds: 3600,
				Pools: []DHCPPool{{First: "198.51.100.10", Last: "198.51.100.254"}},
			},
		}},
	}
}

// A block nothing serves: every machine in it configures itself.
func staticNetwork() *IPNetwork {
	return &IPNetwork{
		Name: "static",
		Blocks: []IPBlock{{
			CIDR: "192.0.2.0/28", Gateway: "192.0.2.1",
			Addresses: []IPAddress{
				{IP: "192.0.2.2", Kind: IPKindStatic, MAC: "bc:24:11:00:00:01", AssignedTo: "mail"},
				{IP: "192.0.2.3", Kind: IPKindHeld, AssignedTo: "customer x"},
			},
		}},
	}
}

func TestIPNetworksInUseAreValid(t *testing.T) {
	for _, n := range []*IPNetwork{sharedNetwork(), isolatedNetwork(), staticNetwork()} {
		if err := ValidateIPNetwork(n); err != nil {
			t.Errorf("%s: %v", n.Name, err)
		}
	}
}

func TestIPNetworkRefusals(t *testing.T) {
	for _, c := range []struct {
		name string
		base func() *IPNetwork
		edit func(*IPNetwork)
		want string
	}{
		{"private block", sharedNetwork, func(n *IPNetwork) { n.Blocks[0].CIDR = "10.1.1.0/24" }, "not a public block"},
		{"block containing private space", sharedNetwork, func(n *IPNetwork) { n.Blocks[0].CIDR = "8.0.0.0/5" }, "between /8"},
		{"host bits", sharedNetwork, func(n *IPNetwork) { n.Blocks[0].CIDR = "203.0.113.1/24" }, "not an IPv4 block"},
		{"gateway outside", sharedNetwork, func(n *IPNetwork) { n.Blocks[0].Gateway = "203.0.114.1" }, "not a usable address"},
		{"gateway is broadcast", sharedNetwork, func(n *IPNetwork) { n.Blocks[0].Gateway = "203.0.113.255" }, "not a usable address"},
		{"lease not offered", sharedNetwork, func(n *IPNetwork) { n.Blocks[0].DHCP.LeaseSeconds = 4000 }, "lease time"},
		{"no dns", sharedNetwork, func(n *IPNetwork) { n.Blocks[0].DHCP.DNSServers = nil }, "DNS server"},
		{"filter without prefix", sharedNetwork, func(n *IPNetwork) { n.MACPrefix = "" }, "needs the network's MAC prefix"},
		{"multicast prefix", sharedNetwork, func(n *IPNetwork) { n.MACPrefix = "03:aa:bb" }, "multicast"},
		{"reservation the filter ignores", sharedNetwork, func(n *IPNetwork) { n.Blocks[0].Addresses[1].MAC = "bc:24:11:00:00:01" }, "would ignore it"},
		{"one mac twice", sharedNetwork, func(n *IPNetwork) {
			n.Blocks[0].Addresses = append(n.Blocks[0].Addresses, IPAddress{IP: "203.0.113.37", Kind: IPKindDHCP, MAC: "02:aa:bb:11:30:36"})
		}, "already belongs to"},
		{"one mac on a static and a reservation", sharedNetwork, func(n *IPNetwork) { n.Blocks[0].Addresses[0].MAC = "02:aa:bb:11:30:36" }, "already belongs to"},
		{"reserved gateway", sharedNetwork, func(n *IPNetwork) { n.Blocks[0].Addresses[1].IP = "203.0.113.1" }, "is the gateway"},
		{"listed twice", sharedNetwork, func(n *IPNetwork) { n.Blocks[0].Addresses[1].IP = "203.0.113.35" }, "listed twice"},
		{"reservation without a mac", sharedNetwork, func(n *IPNetwork) { n.Blocks[0].Addresses[1].MAC = "" }, "give one"},
		{"unknown kind", sharedNetwork, func(n *IPNetwork) { n.Blocks[0].Addresses[1].Kind = "lent" }, "not dhcp, static or held"},
		{"static marked in use", sharedNetwork, func(n *IPNetwork) { n.Blocks[0].Addresses[0].InUse = true }, "only a DHCP address"},
		{"held with a mac", staticNetwork, func(n *IPNetwork) { n.Blocks[0].Addresses[1].MAC = "bc:24:11:00:00:02" }, "nothing has its MAC"},
		{"reservation in a block nothing serves", staticNetwork, func(n *IPNetwork) { n.Blocks[0].Addresses[0].Kind = IPKindDHCP }, "not served by DHCP"},
		{"served block with DHCP off", sharedNetwork, func(n *IPNetwork) { n.DHCP = nil }, "DHCP is off"},
		{"pool on a shared segment", isolatedNetwork, func(n *IPNetwork) { n.Isolated, n.DHCP.BootFile = false, "" }, "a pool needs the MAC filter"},
		{"network boot on a shared segment", isolatedNetwork, func(n *IPNetwork) { n.Isolated, n.Blocks[0].DHCP.Pools = false, nil }, "network boot needs the MAC filter"},
		{"network boot with no server", isolatedNetwork, func(n *IPNetwork) { n.DHCP.NextServer = "" }, "next server"},
		{"pool over the gateway", isolatedNetwork, func(n *IPNetwork) { n.Blocks[0].DHCP.Pools[0].First = "198.51.100.1" }, "includes the gateway"},
		{"pool backwards", isolatedNetwork, func(n *IPNetwork) {
			n.Blocks[0].DHCP.Pools[0] = DHCPPool{First: "198.51.100.20", Last: "198.51.100.10"}
		}, "backwards"},
		{"pools overlap", isolatedNetwork, func(n *IPNetwork) {
			n.Blocks[0].DHCP.Pools = append(n.Blocks[0].DHCP.Pools, DHCPPool{First: "198.51.100.5", Last: "198.51.100.10"})
		}, "overlaps another"},
		{"pool over a static address", isolatedNetwork, func(n *IPNetwork) {
			n.Blocks[0].Addresses = []IPAddress{{IP: "198.51.100.35", Kind: IPKindStatic}}
		}, "a pool would lease it"},
		{"pool over a held address", isolatedNetwork, func(n *IPNetwork) {
			n.Blocks[0].Addresses = []IPAddress{{IP: "198.51.100.35", Kind: IPKindHeld}}
		}, "a pool would lease it"},
		{"standby alone", isolatedNetwork, func(n *IPNetwork) { n.DHCPServers = n.DHCPServers[1:] }, "needs a primary"},
		{"two primaries", isolatedNetwork, func(n *IPNetwork) { n.DHCPServers[1].Role = DHCPRolePrimary }, "one primary"},
		{"pair with no HA address", isolatedNetwork, func(n *IPNetwork) { n.DHCPServers[1].HAAddress = "" }, "reach each other"},
		{"pair sharing an HA address", isolatedNetwork, func(n *IPNetwork) { n.DHCPServers[1].HAAddress = "10.0.0.2" }, "cannot share"},
		{"bridge with shell in it", sharedNetwork, func(n *IPNetwork) { n.DHCP.Bridge = "vmbr0;x" }, "bridge name"},
	} {
		t.Run(c.name, func(t *testing.T) {
			n := c.base()
			c.edit(n)
			if err := ValidateIPNetwork(n); err == nil || !strings.Contains(err.Error(), c.want) {
				t.Fatalf("got %v, want %q", err, c.want)
			}
		})
	}
}

// A MAC filter makes a shared segment's pool safe, so it is allowed, and a
// reservation inside a pool is Kea's to keep apart.
func TestDHCPPoolBehindTheFilter(t *testing.T) {
	n := sharedNetwork()
	n.Blocks[0].DHCP.Pools = []DHCPPool{{First: "203.0.113.36", Last: "203.0.113.50"}}
	if err := ValidateIPNetwork(n); err != nil {
		t.Fatal(err)
	}
}

func TestBlockUsage(t *testing.T) {
	n := sharedNetwork()
	b := &n.Blocks[0]
	b.Addresses = append(b.Addresses,
		IPAddress{IP: "203.0.113.37", Kind: IPKindDHCP, MAC: "02:aa:bb:11:30:37", InUse: true},
		IPAddress{IP: "203.0.113.60", Kind: IPKindHeld})
	b.DHCP.Pools = []DHCPPool{{First: "203.0.113.36", Last: "203.0.113.50"}}
	got := BlockUsage(b)
	want := IPBlockUsage{
		Usable: 254, Gateway: 1, Static: 1, Held: 1, Reserved: 2, ReservedInUse: 1,
		// 36 to 50 is 15 addresses, two of them reserved.
		Pool: 13, Free: 254 - 1 - 1 - 1 - 2 - 13,
	}
	if got != want {
		t.Fatalf("got %+v\nwant %+v", got, want)
	}
	if got.Used() != 3 {
		t.Fatalf("used %d", got.Used())
	}

	// A block nothing serves has no pool, whatever is left in it.
	s := staticNetwork()
	if got := BlockUsage(&s.Blocks[0]); got != (IPBlockUsage{Usable: 14, Gateway: 1, Static: 1, Held: 1, Free: 11}) {
		t.Fatalf("%+v", got)
	}
	// A /8 is counted, not listed.
	if got := BlockUsage(&IPBlock{CIDR: "44.0.0.0/8", Gateway: "44.0.0.1"}); got.Usable != 1<<24-2 || got.Free != 1<<24-3 {
		t.Fatalf("%+v", got)
	}
}

func TestMACFor(t *testing.T) {
	for ip, want := range map[string]string{
		"203.0.113.36":  "02:aa:bb:11:30:36",
		"203.0.113.50":  "02:aa:bb:11:30:50",
		"203.0.7.5":     "02:aa:bb:00:70:05",
		"203.0.255.254": "02:aa:bb:25:52:54",
	} {
		if got, err := MACFor("02:aa:bb", ip); err != nil || got != want {
			t.Errorf("%s: got %s, %v; want %s", ip, got, err, want)
		}
	}
	if _, err := MACFor("", "203.0.113.36"); err == nil {
		t.Error("generated a MAC from no prefix")
	}
}

func TestIPRange(t *testing.T) {
	got, err := IPRange("203.0.113.36", "203.0.113.50")
	if err != nil || len(got) != 15 || got[0] != "203.0.113.36" || got[14] != "203.0.113.50" {
		t.Fatalf("%v %v", got, err)
	}
	for _, c := range [][2]string{{"203.0.113.50", "203.0.113.36"}, {"203.0.0.0", "203.0.255.255"}, {"x", "y"}} {
		if _, err := IPRange(c[0], c[1]); err == nil {
			t.Errorf("accepted %v", c)
		}
	}
	// The top of the address space has no next address to stop at.
	if got, err := IPRange("255.255.255.254", "255.255.255.255"); err != nil || len(got) != 2 {
		t.Errorf("%v %v", got, err)
	}
}

func TestDHCPTimers(t *testing.T) {
	for lease, want := range map[int][2]int{900: {225, 450}, 1800: {450, 900}, 3600: {900, 1800}, 86400: {900, 1800}} {
		renew, rebind := DHCPTimers(lease)
		if renew != want[0] || rebind != want[1] {
			t.Errorf("%d: %d/%d, want %v", lease, renew, rebind, want)
		}
	}
}

func TestIPOverlap(t *testing.T) {
	if _, _, overlap := IPOverlap([]string{"203.0.113.0/24", "192.0.2.0/24"}); overlap {
		t.Error("unrelated blocks overlap")
	}
	if _, _, overlap := IPOverlap([]string{"203.0.113.0/24", "192.0.2.0/24", "203.0.113.128/25"}); !overlap {
		t.Error("missed an overlap")
	}
}

func TestCheckDHCPPlacement(t *testing.T) {
	dc1, dc2 := uuid.New(), uuid.New()
	n := isolatedNetwork()
	a, b := n.DHCPServers[0].HypervisorID, n.DHCPServers[1].HypervisorID
	n.Clusters = []IPNetworkCluster{{HiveID: dc1}, {HiveID: dc2}}
	if err := CheckDHCPPlacement(n, map[uuid.UUID]uuid.UUID{a: dc2, b: dc2}); err != nil {
		t.Errorf("a pair in one of two attached clusters: %v", err)
	}
	if err := CheckDHCPPlacement(n, map[uuid.UUID]uuid.UUID{a: dc1, b: dc2}); err == nil {
		t.Error("allowed a pair across clusters")
	}
	if err := CheckDHCPPlacement(n, map[uuid.UUID]uuid.UUID{a: dc1}); err == nil {
		t.Error("allowed a server in no cluster")
	}
	n.Clusters = n.Clusters[:1]
	if err := CheckDHCPPlacement(n, map[uuid.UUID]uuid.UUID{a: dc2, b: dc2}); err == nil {
		t.Error("allowed servers in a cluster that is not attached")
	}
}

func TestIPWarnings(t *testing.T) {
	n := isolatedNetwork()
	if w := IPWarnings(n, 3); len(w) != 0 {
		t.Errorf("a pair warns: %v", w)
	}
	n.DHCPServers = n.DHCPServers[:1]
	if w := IPWarnings(n, 1); len(w) != 0 {
		t.Errorf("one hypervisor needs no DR server: %v", w)
	}
	if w := IPWarnings(n, 2); len(w) != 1 || !strings.Contains(w[0], "No DR") {
		t.Errorf("%v", w)
	}
	n.DHCPServers = nil
	if w := IPWarnings(n, 2); len(w) != 1 || !strings.Contains(w[0], "No DHCP server") {
		t.Errorf("%v", w)
	}
	if w := IPWarnings(staticNetwork(), 5); len(w) != 0 {
		t.Errorf("a network without DHCP warns about DHCP: %v", w)
	}
}
