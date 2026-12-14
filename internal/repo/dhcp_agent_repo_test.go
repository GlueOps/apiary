package repo

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"github.com/glueops/apiary/internal/models/tenant"
	"github.com/glueops/apiary/internal/testsupport"
)

var dhcpAgentTestSchema = testsupport.SchemaName("apiary_repo_dhcp_agent_test")

func dhcpAgentDB(t *testing.T) *gorm.DB {
	t.Helper()
	db := testsupport.OpenSchema(t, dhcpAgentTestSchema,
		&tenant.Hive{}, &tenant.Swarm{}, &tenant.Bee{}, &tenant.Hypervisor{},
		&tenant.IPNetwork{}, &tenant.IPNetworkCluster{}, &tenant.IPBlock{}, &tenant.IPAddress{},
		&tenant.DHCPService{}, &tenant.DHCPServer{}, &tenant.DHCPSubnet{}, &tenant.DHCPPool{}, &tenant.DHCPLease{})
	if err := db.Exec(`TRUNCATE ip_networks, hypervisors, bees, hives CASCADE`).Error; err != nil {
		t.Fatal(err)
	}
	return db
}

// dhcpNet is a MAC-filtered network serving one block, with a server row for
// the host running the returned bee.
type dhcpNet struct {
	net   tenant.IPNetwork
	block tenant.IPBlock
	bee   tenant.Bee
}

func seedDHCPNet(t *testing.T, db *gorm.DB, name, cidr, gw, role string) dhcpNet {
	t.Helper()
	bee := tenant.Bee{APIKeyID: uuid.New()}
	must(t, db.Create(&bee).Error)
	hv := tenant.Hypervisor{BeeID: &bee.ID, Address: "10.0.0.1"}
	must(t, db.Create(&hv).Error)

	n := tenant.IPNetwork{Name: name, MACPrefix: "bc:24:11"}
	must(t, db.Create(&n).Error)
	must(t, db.Create(&tenant.DHCPService{NetworkID: n.ID, Bridge: "vmbr0", MACFilter: true}).Error)
	b := tenant.IPBlock{NetworkID: n.ID, CIDR: cidr, Gateway: gw}
	must(t, db.Create(&b).Error)
	must(t, db.Create(&tenant.DHCPSubnet{BlockID: b.ID, KeaID: 1, LeaseSeconds: 3600, DNSServers: []string{}}).Error)
	must(t, db.Create(&tenant.DHCPServer{HypervisorID: hv.ID, NetworkID: n.ID, Role: role}).Error)
	return dhcpNet{n, b, bee}
}

func must(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

func lease(ip, mac string) DHCPLeaseReport {
	return DHCPLeaseReport{IP: ip, MAC: mac, State: tenant.DHCPLeaseAssigned}
}

// A1 and R6: the network is found from the bee's own hypervisor; a host that
// serves nothing is told "none", and only after a lookup that succeeded.
func TestDHCPAssignmentComesFromTheBeesOwnHost(t *testing.T) {
	db := dhcpAgentDB(t)
	ctx := context.Background()
	x := seedDHCPNet(t, db, "x", "198.51.100.0/24", "198.51.100.1", tenant.DHCPRolePrimary)
	y := seedDHCPNet(t, db, "y", "203.0.113.0/24", "203.0.113.1", tenant.DHCPRolePrimary)

	a, err := DHCPAssignmentForBee(ctx, db, x.bee.ID)
	must(t, err)
	if a.Role != tenant.DHCPRolePrimary || a.Desired == nil || a.Desired.NetworkID != x.net.ID.String() {
		t.Fatalf("x's bee got %+v", a)
	}
	if len(a.Desired.Subnets) != 1 || a.Desired.Subnets[0].CIDR != "198.51.100.0/24" {
		t.Fatalf("x's bee was handed %+v; y is %s", a.Desired.Subnets, y.net.ID)
	}
	if a.Digest != a.Desired.Digest() {
		t.Fatal("the heartbeat digest is not the digest of what /agent/dhcp serves")
	}

	stranger := tenant.Bee{APIKeyID: uuid.New()}
	must(t, db.Create(&stranger).Error)
	must(t, db.Create(&tenant.Hypervisor{BeeID: &stranger.ID, Address: "10.0.0.9"}).Error)
	a, err = DHCPAssignmentForBee(ctx, db, stranger.ID)
	must(t, err)
	if a.Role != DHCPRoleNone || a.Desired != nil {
		t.Fatalf("a host serving nothing got %+v", a)
	}
}

// A9: a standby is told it is one, and handed nothing to serve.
func TestDHCPStandbyGetsNoConfig(t *testing.T) {
	db := dhcpAgentDB(t)
	s := seedDHCPNet(t, db, "s", "198.51.100.0/24", "198.51.100.1", tenant.DHCPRoleStandby)
	a, err := DHCPAssignmentForBee(context.Background(), db, s.bee.ID)
	must(t, err)
	if a.Role != tenant.DHCPRoleStandby || a.Desired != nil || a.Digest != "" {
		t.Fatalf("standby got %+v", a)
	}
}

// A2: only the primary is believed, only inside the served blocks, and one
// network's report never touches another's leases.
func TestLeasesAreBelievedOnlyFromThePrimaryAndOnlyInsideServedBlocks(t *testing.T) {
	db := dhcpAgentDB(t)
	ctx := context.Background()
	now := time.Now()
	x := seedDHCPNet(t, db, "x", "198.51.100.0/24", "198.51.100.1", tenant.DHCPRolePrimary)
	y := seedDHCPNet(t, db, "y", "203.0.113.0/24", "203.0.113.1", tenant.DHCPRolePrimary)
	sb := seedDHCPNet(t, db, "sb", "192.0.2.0/24", "192.0.2.1", tenant.DHCPRoleStandby)

	_, _, err := ReplaceDHCPLeases(ctx, db, y.bee.ID, []DHCPLeaseReport{lease("203.0.113.50", "bc:24:11:00:00:50")}, now)
	must(t, err)

	kept, dropped, err := ReplaceDHCPLeases(ctx, db, x.bee.ID, []DHCPLeaseReport{
		lease("198.51.100.50", "BC:24:11:00:00:01"),
		lease("198.51.100.50", "bc:24:11:00:00:02"), // repeated
		lease("203.0.113.50", "bc:24:11:00:00:03"),  // y's block
		lease("10.9.9.9", "bc:24:11:00:00:04"),      // nobody's
		lease("2001:db8::1", "bc:24:11:00:00:05"),   // not IPv4
		lease("198.51.100.51", "not-a-mac"),
		{IP: "198.51.100.52", MAC: "bc:24:11:00:00:06", State: "expired-reclaimed"},
	}, now)
	must(t, err)
	if kept != 1 || dropped != 6 {
		t.Fatalf("kept %d dropped %d, want 1 and 6", kept, dropped)
	}

	var got []tenant.DHCPLease
	must(t, db.Order("ip").Find(&got).Error)
	if len(got) != 2 || got[0].IP != "198.51.100.50" || got[0].MAC != "bc:24:11:00:00:01" ||
		got[0].BlockID != x.block.ID || got[1].IP != "203.0.113.50" || got[1].NetworkID != y.net.ID {
		t.Fatalf("leases = %+v", got)
	}

	_, _, err = ReplaceDHCPLeases(ctx, db, sb.bee.ID, []DHCPLeaseReport{lease("192.0.2.9", "bc:24:11:00:00:09")}, now)
	if !errors.Is(err, ErrNotDHCPPrimary) {
		t.Fatalf("standby's report: err = %v, want ErrNotDHCPPrimary", err)
	}
	stranger := tenant.Bee{APIKeyID: uuid.New()}
	must(t, db.Create(&stranger).Error)
	_, _, err = ReplaceDHCPLeases(ctx, db, stranger.ID, nil, now)
	if !errors.Is(err, ErrNotDHCPPrimary) {
		t.Fatalf("non-server's report: err = %v, want ErrNotDHCPPrimary", err)
	}

	var n tenant.IPNetwork
	must(t, db.First(&n, "id = ?", x.net.ID).Error)
	if n.LeasesReportedAt == nil {
		t.Fatal("leases_reported_at was not stamped")
	}
}

// A report replaces the previous one: a lease that has gone is gone.
func TestLeaseReportReplaces(t *testing.T) {
	db := dhcpAgentDB(t)
	ctx := context.Background()
	x := seedDHCPNet(t, db, "x", "198.51.100.0/24", "198.51.100.1", tenant.DHCPRolePrimary)
	_, _, err := ReplaceDHCPLeases(ctx, db, x.bee.ID, []DHCPLeaseReport{
		lease("198.51.100.50", "bc:24:11:00:00:01"), lease("198.51.100.51", "bc:24:11:00:00:02"),
	}, time.Now())
	must(t, err)
	_, _, err = ReplaceDHCPLeases(ctx, db, x.bee.ID, []DHCPLeaseReport{lease("198.51.100.51", "bc:24:11:00:00:02")}, time.Now())
	must(t, err)
	var n int64
	must(t, db.Model(&tenant.DHCPLease{}).Count(&n).Error)
	if n != 1 {
		t.Fatalf("%d leases after a report of one", n)
	}
}

// A3 and A4: what a client sent is sanitised on arrival, and a report larger
// than the served space is refused whole.
func TestLeaseReportSanitisesAndIsBounded(t *testing.T) {
	db := dhcpAgentDB(t)
	ctx := context.Background()
	x := seedDHCPNet(t, db, "x", "198.51.100.0/30", "198.51.100.1", tenant.DHCPRolePrimary)

	_, _, err := ReplaceDHCPLeases(ctx, db, x.bee.ID, []DHCPLeaseReport{{
		IP: "198.51.100.2", MAC: "bc:24:11:00:00:01", State: tenant.DHCPLeaseAssigned,
		Hostname: "<img src=x onerror=alert(1)>\x07" + strings.Repeat("h", 400),
		ClientID: "ff:5a:3b:2c:1d:00:01:00:01:2c:3d:4e:5f:bc:24:11:aa:bb:cc",
	}}, time.Now())
	must(t, err)
	var l tenant.DHCPLease
	must(t, db.First(&l).Error)
	if len(l.Hostname) != tenant.MaxLeaseHostname || strings.ContainsRune(l.Hostname, '\x07') {
		t.Fatalf("hostname stored as %q", l.Hostname)
	}
	if l.DUID != "000100012c3d4e5fbc2411aabbcc" {
		t.Fatalf("duid = %q, derived server-side from the client id", l.DUID)
	}

	five := make([]DHCPLeaseReport, 5) // a /30 has four addresses
	for i := range five {
		five[i] = lease("198.51.100.2", "bc:24:11:00:00:01")
	}
	if _, _, err := ReplaceDHCPLeases(ctx, db, x.bee.ID, five, time.Now()); !errors.Is(err, ErrTooManyLeases) {
		t.Fatalf("oversized report: err = %v, want ErrTooManyLeases", err)
	}
	var n int64
	must(t, db.Model(&tenant.DHCPLease{}).Count(&n).Error)
	if n != 1 {
		t.Fatal("a refused report changed the stored leases")
	}
}

func TestDHCPReportIsStoredOnlyWhenItChanges(t *testing.T) {
	db := dhcpAgentDB(t)
	ctx := context.Background()
	x := seedDHCPNet(t, db, "x", "198.51.100.0/24", "198.51.100.1", tenant.DHCPRolePrimary)
	first := time.Now().Add(-time.Hour)
	r := DHCPReport{AppliedDigest: "sha256:aa", Status: tenant.DHCPStatusOK}
	must(t, RecordDHCPReport(ctx, db, x.bee.ID, r, first))
	must(t, RecordDHCPReport(ctx, db, x.bee.ID, r, time.Now()))
	var s tenant.DHCPServer
	must(t, db.First(&s, "network_id = ?", x.net.ID).Error)
	if s.AppliedDigest != "sha256:aa" || s.StatusAt == nil || !s.StatusAt.Equal(first.Truncate(time.Microsecond)) {
		t.Fatalf("server row = %+v; status_at should be when the status last changed", s)
	}

	stranger := tenant.Bee{APIKeyID: uuid.New()}
	must(t, db.Create(&stranger).Error)
	must(t, RecordDHCPReport(ctx, db, stranger.ID, r, time.Now()))
}
