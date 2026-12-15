package tenant

import (
	"errors"
	"strings"
	"testing"

	"github.com/google/uuid"
)

func servedNetwork(macFilter, isolated bool) (*IPNetwork, *DHCPServer) {
	n := &IPNetwork{
		ID: uuid.New(), Name: "public", MACPrefix: "bc:24:11", Isolated: isolated,
		DHCP: &DHCPService{
			Bridge: "vmbr_public", MACFilter: macFilter, NextServer: "192.0.2.5",
			BootFile: "debian-installer/amd64/bootnetx64.efi",
		},
		Blocks: []IPBlock{
			{
				ID: uuid.New(), CIDR: "198.51.100.0/24", Gateway: "198.51.100.1",
				Addresses: []IPAddress{
					{IP: "198.51.100.20", Kind: IPKindDHCP, MAC: "bc:24:11:00:00:02"},
					{IP: "198.51.100.10", Kind: IPKindDHCP, MAC: "bc:24:11:00:00:01"},
					{IP: "198.51.100.30", Kind: IPKindStatic},
				},
				DHCP: &DHCPSubnet{
					KeaID: 2, LeaseSeconds: 3600, DNSServers: []string{"9.9.9.9"},
					Pools: []DHCPPool{{First: "198.51.100.150", Last: "198.51.100.200"}, {First: "198.51.100.100", Last: "198.51.100.120"}},
				},
			},
			{ID: uuid.New(), CIDR: "203.0.113.0/28", Gateway: "203.0.113.1"}, // recorded, not served
			{
				ID: uuid.New(), CIDR: "192.0.2.0/27", Gateway: "192.0.2.1",
				DHCP: &DHCPSubnet{KeaID: 1, LeaseSeconds: 600, DNSServers: []string{}},
			},
		},
	}
	return n, &DHCPServer{NetworkID: n.ID, Role: DHCPRolePrimary}
}

func TestDesiredServesOnlyServedBlocksInKeaIDOrder(t *testing.T) {
	n, s := servedNetwork(true, false)
	d, err := BuildDHCPDesired(n, s)
	if err != nil {
		t.Fatal(err)
	}
	if len(d.Subnets) != 2 || d.Subnets[0].ID != 1 || d.Subnets[1].ID != 2 {
		t.Fatalf("subnets = %+v, want ids 1 and 2 only", d.Subnets)
	}
	sub := d.Subnets[1]
	if sub.RenewSeconds != 900 || sub.RebindSeconds != 1800 {
		t.Fatalf("timers = %d/%d, want 900/1800", sub.RenewSeconds, sub.RebindSeconds)
	}
	if len(sub.Reservations) != 2 || sub.Reservations[0].IP != "198.51.100.10" {
		t.Fatalf("reservations = %+v, want the two dhcp addresses in address order, no static", sub.Reservations)
	}
	if sub.Pools[0].First != "198.51.100.100" {
		t.Fatalf("pools not in address order: %+v", sub.Pools)
	}
	if d.MACPrefix != "bc:24:11" || d.BootFile == "" {
		t.Fatalf("filtered network lost its prefix or boot file: %+v", d)
	}
}

// A5: on an unguarded network (no MAC filter, not isolated) pools and network
// boot never reach Kea, even when rows for them exist.
func TestDesiredDropsPoolsAndBootOnAnUnguardedNetwork(t *testing.T) {
	n, s := servedNetwork(false, false)
	d, err := BuildDHCPDesired(n, s)
	if err != nil {
		t.Fatal(err)
	}
	for _, sub := range d.Subnets {
		if len(sub.Pools) != 0 {
			t.Fatalf("subnet %d serves pools on an unguarded network: %+v", sub.ID, sub.Pools)
		}
	}
	if d.BootFile != "" || d.MACPrefix != "" {
		t.Fatalf("unguarded network got boot or prefix: %+v", d)
	}
	if len(d.Subnets[1].Reservations) != 2 {
		t.Fatal("reservations are one exact MAC each and must survive")
	}
}

func TestDesiredIsolatedNetworkServesPoolsWithoutAPrefix(t *testing.T) {
	n, s := servedNetwork(false, true)
	d, _ := BuildDHCPDesired(n, s)
	if d.MACPrefix != "" || len(d.Subnets[1].Pools) != 2 {
		t.Fatalf("isolated network: prefix %q pools %+v", d.MACPrefix, d.Subnets[1].Pools)
	}
}

func TestDesiredServerOverridesWin(t *testing.T) {
	n, s := servedNetwork(true, false)
	s.Bridge, s.ServerIdentifier = "vmbr9", "192.0.2.9"
	d, _ := BuildDHCPDesired(n, s)
	if d.Bridge != "vmbr9" || d.ServerIdentifier != "192.0.2.9" || d.NextServer != "192.0.2.5" {
		t.Fatalf("overrides: %+v", d)
	}
}

func TestDesiredDigestIgnoresRowOrderButNotContent(t *testing.T) {
	n, s := servedNetwork(true, false)
	a, _ := BuildDHCPDesired(n, s)
	n.Blocks[0], n.Blocks[2] = n.Blocks[2], n.Blocks[0]
	b, _ := BuildDHCPDesired(n, s)
	if a.Digest() != b.Digest() {
		t.Fatal("reordering rows changed the digest")
	}
	n.Blocks[2].DHCP.LeaseSeconds = 7200
	c, _ := BuildDHCPDesired(n, s)
	if c.Digest() == a.Digest() || !strings.HasPrefix(a.Digest(), "sha256:") {
		t.Fatal("a content change kept the digest")
	}
}

func TestDesiredRefusesANetworkWithDHCPOff(t *testing.T) {
	n, s := servedNetwork(true, false)
	n.DHCP = nil
	if _, err := BuildDHCPDesired(n, s); !errors.Is(err, ErrDHCPOff) {
		t.Fatalf("err = %v, want ErrDHCPOff", err)
	}
}

// A3: whatever a client calls itself is stored as printable ASCII, capped.
func TestLeaseHostnameIsSanitised(t *testing.T) {
	in := "<script>alert(1)</script>\x00\x1b[31m\u202e" + strings.Repeat("a", 1024)
	got := SanitizeLeaseHostname(in)
	if len(got) != MaxLeaseHostname {
		t.Fatalf("len = %d, want %d", len(got), MaxLeaseHostname)
	}
	for _, r := range got {
		if r < 0x20 || r > 0x7e {
			t.Fatalf("non-printable %q survived", r)
		}
	}
	if SanitizeLeaseHostname("web-01") != "web-01" {
		t.Fatal("an ordinary hostname changed")
	}
}

func TestLeaseIdentifiers(t *testing.T) {
	if NormalizeLeaseMAC("BC-24-11-AA-BB-CC") != "bc:24:11:aa:bb:cc" || NormalizeLeaseMAC("nope") != "" ||
		NormalizeLeaseMAC("00:00:00:00:fe:80:00:00:00:00:00:00:02:00:5e:10:00:00:00:01") != "" {
		t.Fatal("MAC normalisation")
	}
	// RFC 4361: 0xff, IAID 0x5a3b2c1d, then a DUID-LLT.
	cid, ok := NormalizeClientID("FF:5a:3b:2c:1d:00:01:00:01:2c:3d:4e:5f:bc:24:11:aa:bb:cc")
	if !ok || cid != "ff5a3b2c1d000100012c3d4e5fbc2411aabbcc" {
		t.Fatalf("client id = %q %v", cid, ok)
	}
	if got := DUIDFromClientID(cid); got != "000100012c3d4e5fbc2411aabbcc" {
		t.Fatalf("duid = %q", got)
	}
	// Type 1 (hardware) client ids carry no DUID.
	if got := DUIDFromClientID("01bc2411aabbcc"); got != "" {
		t.Fatalf("hardware client id gave duid %q", got)
	}
	if _, ok := NormalizeClientID("zz"); ok {
		t.Fatal("non-hex client id accepted")
	}
}

// A lease inside a pool counts once as leased; one on a reservation does not
// count again.
func TestBlockUsageCountsPoolLeases(t *testing.T) {
	n, _ := servedNetwork(true, false)
	b := &n.Blocks[0]
	b.Leases = []DHCPLease{
		{IP: "198.51.100.100", State: DHCPLeaseAssigned},
		{IP: "198.51.100.101", State: DHCPLeaseAssigned},
		{IP: "198.51.100.102", State: DHCPLeaseDeclined},
		{IP: "198.51.100.10", State: DHCPLeaseAssigned},  // the reservation
		{IP: "198.51.100.250", State: DHCPLeaseAssigned}, // outside every pool
	}
	u := BlockUsage(b)
	if u.PoolLeased != 2 {
		t.Fatalf("pool leased = %d, want 2", u.PoolLeased)
	}
	if u.Used() != u.Gateway+u.Static+u.ReservedInUse+2 {
		t.Fatalf("used = %d does not include the pool leases", u.Used())
	}
}
