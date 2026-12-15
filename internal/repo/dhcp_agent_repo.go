package repo

import (
	"context"
	"errors"
	"fmt"
	"net/netip"
	"slices"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"github.com/glueops/apiary/internal/models/tenant"
)

// The agent's side of DHCP: which network a host serves, what it reports back.

// DHCPRoleNone is a host that serves no network. Distinct from an unknown
// role: that is an error and means hold.
const DHCPRoleNone = "none"

// DHCPAssignment is what one host is to DHCP.
type DHCPAssignment struct {
	Role string
	// Set for a primary, and for a standby once its pair is ready. A standby
	// without it keeps Kea stopped.
	Desired *tenant.DHCPDesired
	Digest  string
	// HACertSHA256 is the fingerprint of the HA certificate stored for this
	// server, "" when none: the agent uploads its own when they differ.
	HACertSHA256 string
	// PartnerRunning is set for a standby with a ready pair: whether its
	// primary's agent checked in recently and reported Kea running in HA. A
	// standby that cannot reach a running primary stops, so that two servers
	// never serve one segment.
	PartnerRunning *bool
}

// ErrNotDHCPServer refuses leases or a certificate from a host that is not a
// DHCP server.
var ErrNotDHCPServer = errors.New("dhcp: this host is not a DHCP server")

// ErrTooManyLeases refuses a lease report larger than the address space the
// network serves, which no honest server can hold.
var ErrTooManyLeases = errors.New("dhcp: more leases than the served blocks have addresses")

// dhcpPartnerFresh is how recently a primary's agent must have checked in to
// count as running. Three or so of its heartbeat cycles.
const dhcpPartnerFresh = 90 * time.Second

// dhcpServerForBee finds the DHCP server row of the host running beeID, or
// nil when that host serves no network.
func dhcpServerForBee(tx *gorm.DB, beeID uuid.UUID) (*tenant.DHCPServer, error) {
	var s tenant.DHCPServer
	err := tx.Model(&tenant.DHCPServer{}).
		Joins("JOIN hypervisors h ON h.id = dhcp_servers.hypervisor_id").
		Where("h.bee_id = ?", beeID).Take(&s).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("dhcp: resolve the bee's server row: %w", err)
	}
	return &s, nil
}

// DHCPAssignmentForBee says what the host running beeID is to DHCP.
//
// The network comes from the bee's own hypervisor and nothing else: there is
// no parameter a bee could use to ask about another network. Role "none"
// is returned only when the lookup succeeded and found no server row; any
// failure is an error, and the caller holds.
func DHCPAssignmentForBee(ctx context.Context, db *gorm.DB, beeID uuid.UUID, now time.Time) (*DHCPAssignment, error) {
	tx := db.WithContext(ctx)
	s, err := dhcpServerForBee(tx, beeID)
	if err != nil {
		return nil, err
	}
	if s == nil {
		return &DHCPAssignment{Role: DHCPRoleNone}, nil
	}
	n, err := ipGet(tx, s.NetworkID)
	if err != nil {
		return nil, fmt.Errorf("dhcp: load the served network: %w", err)
	}
	d, err := tenant.BuildDHCPDesired(n, s)
	if err != nil {
		return nil, err
	}
	a := &DHCPAssignment{Role: s.Role, HACertSHA256: tenant.DHCPHACertSHA256(s.HACert)}
	if s.Role == tenant.DHCPRoleStandby && d.HA == nil {
		// Not half a pair: without HA the standby would be a second,
		// unsynchronised server on the segment.
		return a, nil
	}
	a.Desired, a.Digest = d, d.Digest()
	if s.Role == tenant.DHCPRoleStandby {
		running, err := dhcpPrimaryRunning(tx, n, now)
		if err != nil {
			return nil, err
		}
		a.PartnerRunning = &running
	}
	return a, nil
}

// dhcpPrimaryRunning is whether n's primary is running Kea in HA, as far as
// the control plane can tell: its agent checked in recently and its last
// report had an HA state.
func dhcpPrimaryRunning(tx *gorm.DB, n *tenant.IPNetwork, now time.Time) (bool, error) {
	for i := range n.DHCPServers {
		p := &n.DHCPServers[i]
		if p.Role != tenant.DHCPRolePrimary {
			continue
		}
		if p.HAState == "" {
			return false, nil
		}
		var seen struct{ LastSeenAt *time.Time }
		err := tx.Table("bees").Select("bees.last_seen_at").
			Joins("JOIN hypervisors h ON h.bee_id = bees.id").
			Where("h.id = ?", p.HypervisorID).Take(&seen).Error
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return false, nil
		}
		if err != nil {
			return false, fmt.Errorf("dhcp: when the primary last checked in: %w", err)
		}
		return seen.LastSeenAt != nil && now.Sub(*seen.LastSeenAt) < dhcpPartnerFresh, nil
	}
	return false, nil
}

// DHCPReport is what an agent says about its Kea on a heartbeat.
type DHCPReport struct {
	AppliedDigest string
	Status        string
	Detail        string
	// HAState is Kea's HA state, "" when Kea is not running in a pair.
	HAState              string
	HAPartnerUnreachable bool
}

// RecordDHCPReport stores what the host running beeID says about its Kea.
// A host that serves no network has nowhere to store it, and that is not an
// error. The row is written only when something changed, so StatusAt is when
// the status last changed.
func RecordDHCPReport(ctx context.Context, db *gorm.DB, beeID uuid.UUID, r DHCPReport, now time.Time) error {
	tx := db.WithContext(ctx)
	s, err := dhcpServerForBee(tx, beeID)
	if err != nil || s == nil {
		return err
	}
	if s.AppliedDigest == r.AppliedDigest && s.Status == r.Status && s.StatusDetail == r.Detail &&
		s.HAState == r.HAState && s.HAPartnerUnreachable == r.HAPartnerUnreachable {
		return nil
	}
	return tx.Model(&tenant.DHCPServer{}).Where("hypervisor_id = ?", s.HypervisorID).
		Updates(map[string]any{
			"applied_digest": r.AppliedDigest, "status": r.Status,
			"status_detail": r.Detail, "status_at": now,
			"ha_state": r.HAState, "ha_partner_unreachable": r.HAPartnerUnreachable,
		}).Error
}

// SetDHCPHACert stores the HA certificate the host running beeID made, and
// returns its fingerprint. Only on the caller's own server row: there is no
// way to name another. The certificate is checked here, at the boundary, and
// stored re-encoded, because the partner will pin whatever is stored.
func SetDHCPHACert(ctx context.Context, db *gorm.DB, beeID uuid.UUID, certPEM string, now time.Time) (string, error) {
	clean, sha, err := tenant.ParseDHCPHACert(certPEM, now)
	if err != nil {
		return "", err
	}
	tx := db.WithContext(ctx)
	s, err := dhcpServerForBee(tx, beeID)
	if err != nil {
		return "", err
	}
	if s == nil {
		return "", ErrNotDHCPServer
	}
	if s.HACert == clean {
		return sha, nil
	}
	if err := tx.Model(&tenant.DHCPServer{}).Where("hypervisor_id = ?", s.HypervisorID).
		Update("ha_cert", clean).Error; err != nil {
		return "", err
	}
	return sha, nil
}

// DHCPLeaseReport is one lease as an agent reports it.
type DHCPLeaseReport struct {
	IP        string
	MAC       string
	ClientID  string
	Hostname  string
	State     string
	ExpiresAt *time.Time
}

// ReplaceDHCPLeases replaces the leases of the network the host running beeID
// serves, and returns how many were kept and how many dropped.
//
// Either server of the network is believed, and no other host: the agent
// sends a report only while its own Kea is serving, which in a pair is one
// of the two at a time, and both hold the same leases. Each lease must be IPv4 inside a block the
// network serves; anything else is dropped rather than failing the report, so
// one odd lease does not hide the rest. A report larger than the served
// address space is refused whole: no honest server holds that many.
func ReplaceDHCPLeases(ctx context.Context, db *gorm.DB, beeID uuid.UUID,
	in []DHCPLeaseReport, now time.Time,
) (kept, dropped int, err error) {
	err = db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		s, err := dhcpServerForBee(tx, beeID)
		if err != nil {
			return err
		}
		if s == nil {
			return ErrNotDHCPServer
		}
		var blocks []tenant.IPBlock
		if err := tx.Joins("DHCP").Where("ip_blocks.network_id = ?", s.NetworkID).
			Find(&blocks).Error; err != nil {
			return err
		}
		type served struct {
			id     uuid.UUID
			prefix netip.Prefix
		}
		var nets []served
		capacity := 0
		for _, b := range blocks {
			p, err := netip.ParsePrefix(b.CIDR)
			if b.DHCP == nil || err != nil || !p.Addr().Is4() {
				continue
			}
			nets = append(nets, served{b.ID, p.Masked()})
			capacity += 1 << (32 - p.Bits())
		}
		if len(in) > capacity {
			return ErrTooManyLeases
		}

		rows := make([]tenant.DHCPLease, 0, len(in))
		seen := map[string]bool{}
		for _, l := range in {
			ip, err := netip.ParseAddr(l.IP)
			if err != nil || !ip.Is4() || seen[ip.String()] {
				dropped++
				continue
			}
			i := slices.IndexFunc(nets, func(n served) bool { return n.prefix.Contains(ip) })
			mac := tenant.NormalizeLeaseMAC(l.MAC)
			cid, ok := tenant.NormalizeClientID(l.ClientID)
			if i < 0 || mac == "" || !ok ||
				(l.State != tenant.DHCPLeaseAssigned && l.State != tenant.DHCPLeaseDeclined) {
				dropped++
				continue
			}
			seen[ip.String()] = true
			rows = append(rows, tenant.DHCPLease{
				IP: ip.String(), NetworkID: s.NetworkID, BlockID: nets[i].id,
				MAC: mac, ClientID: cid, DUID: tenant.DUIDFromClientID(cid),
				Hostname: tenant.SanitizeLeaseHostname(l.Hostname),
				State:    l.State, ExpiresAt: l.ExpiresAt,
			})
		}

		if err := tx.Where("network_id = ?", s.NetworkID).Delete(&tenant.DHCPLease{}).Error; err != nil {
			return err
		}
		if len(rows) > 0 {
			// DO NOTHING rather than update: an IP already held by another
			// network's row means overlapping blocks, and the report of this
			// network must not take that row over.
			res := tx.Clauses(clause.OnConflict{DoNothing: true}).CreateInBatches(rows, 500)
			if res.Error != nil {
				return res.Error
			}
			dropped += len(rows) - int(res.RowsAffected)
			kept = int(res.RowsAffected)
		}
		return tx.Model(&tenant.IPNetwork{}).Where("id = ?", s.NetworkID).
			Update("leases_reported_at", now).Error
	})
	if err != nil {
		return 0, 0, err
	}
	return kept, dropped, nil
}
