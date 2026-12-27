package repo

import (
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/x509"
	"encoding/pem"
	"errors"
	"math/big"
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

	a, err := DHCPAssignmentForBee(ctx, db, x.bee.ID, time.Now())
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
	a, err = DHCPAssignmentForBee(ctx, db, stranger.ID, time.Now())
	must(t, err)
	if a.Role != DHCPRoleNone || a.Desired != nil {
		t.Fatalf("a host serving nothing got %+v", a)
	}
}

// R7: a standby whose pair is not ready is told it is one, and handed
// nothing to serve — not half a pair.
func TestDHCPStandbyWithoutAReadyPairGetsNoConfig(t *testing.T) {
	db := dhcpAgentDB(t)
	s := seedDHCPNet(t, db, "s", "198.51.100.0/24", "198.51.100.1", tenant.DHCPRoleStandby)
	a, err := DHCPAssignmentForBee(context.Background(), db, s.bee.ID, time.Now())
	must(t, err)
	if a.Role != tenant.DHCPRoleStandby || a.Desired != nil || a.Digest != "" || a.PartnerRunning != nil {
		t.Fatalf("standby got %+v", a)
	}
}

// A2, R11: only a server of the network is believed, only inside the served
// blocks, and one network's report never touches another's leases.
func TestLeasesAreBelievedOnlyFromAServerAndOnlyInsideServedBlocks(t *testing.T) {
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

	// A standby reports while it serves, after a failover.
	kept, _, err = ReplaceDHCPLeases(ctx, db, sb.bee.ID, []DHCPLeaseReport{lease("192.0.2.9", "bc:24:11:00:00:09")}, now)
	if err != nil || kept != 1 {
		t.Fatalf("standby's report: kept %d err %v", kept, err)
	}
	stranger := tenant.Bee{APIKeyID: uuid.New()}
	must(t, db.Create(&stranger).Error)
	_, _, err = ReplaceDHCPLeases(ctx, db, stranger.ID, nil, now)
	if !errors.Is(err, ErrNotDHCPServer) {
		t.Fatalf("non-server's report: err = %v, want ErrNotDHCPServer", err)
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

func haCert(t *testing.T) string {
	t.Helper()
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	must(t, err)
	tmpl := &x509.Certificate{SerialNumber: big.NewInt(1), NotBefore: time.Now().Add(-time.Hour),
		NotAfter: time.Now().Add(24 * time.Hour)}
	der, err := x509.CreateCertificate(rand.Reader, tmpl, tmpl, &key.PublicKey, key)
	must(t, err)
	return string(pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der}))
}

// addStandby gives x's network a standby on another host, and HA addresses
// to both.
func addStandby(t *testing.T, db *gorm.DB, x dhcpNet) tenant.Bee {
	t.Helper()
	bee := tenant.Bee{APIKeyID: uuid.New()}
	must(t, db.Create(&bee).Error)
	hv := tenant.Hypervisor{BeeID: &bee.ID, Address: "10.0.0.2"}
	must(t, db.Create(&hv).Error)
	must(t, db.Model(&tenant.DHCPServer{}).Where("network_id = ?", x.net.ID).Update("ha_address", "10.1.0.1").Error)
	must(t, db.Create(&tenant.DHCPServer{HypervisorID: hv.ID, NetworkID: x.net.ID, Role: tenant.DHCPRoleStandby,
		HAAddress: "10.1.0.2"}).Error)
	return bee
}

// R7, R6: HA only once both agents have reported a certificate; then each
// side is handed the other, and the standby is told whether its primary is
// running.
func TestDHCPPairIsHandedOutOnlyWhenBothCertificatesAreIn(t *testing.T) {
	db := dhcpAgentDB(t)
	ctx := context.Background()
	now := time.Now()
	x := seedDHCPNet(t, db, "x", "198.51.100.0/24", "198.51.100.1", tenant.DHCPRolePrimary)
	sb := addStandby(t, db, x)

	primaryCert := haCert(t)
	if _, err := SetDHCPHACert(ctx, db, x.bee.ID, primaryCert, now); err != nil {
		t.Fatal(err)
	}
	p, err := DHCPAssignmentForBee(ctx, db, x.bee.ID, now)
	must(t, err)
	if p.Desired == nil || p.Desired.HA != nil || p.HACertSHA256 != tenant.DHCPHACertSHA256(primaryCert) {
		t.Fatalf("primary with one certificate in: %+v", p)
	}
	s, err := DHCPAssignmentForBee(ctx, db, sb.ID, now)
	must(t, err)
	if s.Desired != nil || s.HACertSHA256 != "" {
		t.Fatalf("standby before its certificate: %+v", s)
	}

	standbyCert := haCert(t)
	if _, err := SetDHCPHACert(ctx, db, sb.ID, standbyCert, now); err != nil {
		t.Fatal(err)
	}
	p, err = DHCPAssignmentForBee(ctx, db, x.bee.ID, now)
	must(t, err)
	s, err = DHCPAssignmentForBee(ctx, db, sb.ID, now)
	must(t, err)
	if p.Desired.HA == nil || s.Desired == nil || s.Desired.HA == nil {
		t.Fatalf("pair not handed out: primary %+v standby %+v", p.Desired.HA, s.Desired)
	}
	if p.Desired.HA.PeerCert != standbyCert || s.Desired.HA.PeerCert != primaryCert ||
		p.Desired.HA.PeerAddress != "10.1.0.2" || s.Desired.HA.PeerAddress != "10.1.0.1" ||
		s.Desired.HA.ThisRole != tenant.DHCPRoleStandby || p.PartnerRunning != nil {
		t.Fatalf("the halves do not mirror: primary %+v standby %+v", p.Desired.HA, s.Desired.HA)
	}

	// The primary's agent has not reported an HA state: not running.
	if s.PartnerRunning == nil || *s.PartnerRunning {
		t.Fatalf("partner running = %v before the primary reported", s.PartnerRunning)
	}
	must(t, RecordDHCPReport(ctx, db, x.bee.ID, DHCPReport{Status: tenant.DHCPStatusOK, HAState: "hot-standby"}, now))
	must(t, db.Model(&tenant.Bee{}).Where("id = ?", x.bee.ID).Update("last_seen_at", now.Add(-10*time.Second)).Error)
	s, err = DHCPAssignmentForBee(ctx, db, sb.ID, now)
	must(t, err)
	if s.PartnerRunning == nil || !*s.PartnerRunning {
		t.Fatal("a primary that checked in 10s ago with an HA state is not running")
	}
	// Its agent went quiet: not running, so the standby may take over.
	s, err = DHCPAssignmentForBee(ctx, db, sb.ID, now.Add(2*time.Minute))
	must(t, err)
	if *s.PartnerRunning {
		t.Fatal("a primary silent for two minutes is still running")
	}

	// A new certificate on one side changes both digests: the partner pins
	// it, and this side must reload to present it.
	before := p.Digest
	if _, err := SetDHCPHACert(ctx, db, x.bee.ID, haCert(t), now); err != nil {
		t.Fatal(err)
	}
	p, err = DHCPAssignmentForBee(ctx, db, x.bee.ID, now)
	must(t, err)
	if p.Digest == before {
		t.Fatal("the primary's digest did not change with its own certificate")
	}
}

// R4, R5: a certificate is stored on the caller's own row only, from a DHCP
// server only, and only if it is one the partner can pin.
func TestDHCPHACertGoesOnlyOnTheCallersOwnRow(t *testing.T) {
	db := dhcpAgentDB(t)
	ctx := context.Background()
	now := time.Now()
	x := seedDHCPNet(t, db, "x", "198.51.100.0/24", "198.51.100.1", tenant.DHCPRolePrimary)
	sb := addStandby(t, db, x)

	cert := haCert(t)
	if _, err := SetDHCPHACert(ctx, db, sb.ID, cert, now); err != nil {
		t.Fatal(err)
	}
	var rows []tenant.DHCPServer
	must(t, db.Order("role").Find(&rows).Error)
	if rows[0].Role != tenant.DHCPRolePrimary || rows[0].HACert != "" || rows[1].HACert != cert {
		t.Fatalf("rows = %+v", rows)
	}

	stranger := tenant.Bee{APIKeyID: uuid.New()}
	must(t, db.Create(&stranger).Error)
	if _, err := SetDHCPHACert(ctx, db, stranger.ID, haCert(t), now); !errors.Is(err, ErrNotDHCPServer) {
		t.Fatalf("a host serving nothing: err = %v", err)
	}
	if _, err := SetDHCPHACert(ctx, db, x.bee.ID, cert+cert, now); !errors.Is(err, tenant.ErrBadHACert) {
		t.Fatalf("two certificates: err = %v", err)
	}
}

func TestDHCPReportStoresTheHAState(t *testing.T) {
	db := dhcpAgentDB(t)
	ctx := context.Background()
	x := seedDHCPNet(t, db, "x", "198.51.100.0/24", "198.51.100.1", tenant.DHCPRolePrimary)
	must(t, RecordDHCPReport(ctx, db, x.bee.ID, DHCPReport{Status: tenant.DHCPStatusOK,
		HAState: "partner-down", HAPartnerUnreachable: true}, time.Now()))
	var s tenant.DHCPServer
	must(t, db.First(&s, "network_id = ?", x.net.ID).Error)
	if s.HAState != "partner-down" || !s.HAPartnerUnreachable {
		t.Fatalf("row = %+v", s)
	}
}
