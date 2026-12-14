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
	// Set only for a primary.
	Desired *tenant.DHCPDesired
	Digest  string
}

// ErrNotDHCPPrimary refuses leases from a host that is not its network's
// primary DHCP server.
var ErrNotDHCPPrimary = errors.New("dhcp: this host is not a primary DHCP server")

// ErrTooManyLeases refuses a lease report larger than the address space the
// network serves, which no honest server can hold.
var ErrTooManyLeases = errors.New("dhcp: more leases than the served blocks have addresses")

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
func DHCPAssignmentForBee(ctx context.Context, db *gorm.DB, beeID uuid.UUID) (*DHCPAssignment, error) {
	tx := db.WithContext(ctx)
	s, err := dhcpServerForBee(tx, beeID)
	if err != nil {
		return nil, err
	}
	if s == nil {
		return &DHCPAssignment{Role: DHCPRoleNone}, nil
	}
	if s.Role != tenant.DHCPRolePrimary {
		return &DHCPAssignment{Role: s.Role}, nil
	}
	n, err := ipGet(tx, s.NetworkID)
	if err != nil {
		return nil, fmt.Errorf("dhcp: load the served network: %w", err)
	}
	d, err := tenant.BuildDHCPDesired(n, s)
	if err != nil {
		return nil, err
	}
	return &DHCPAssignment{Role: s.Role, Desired: d, Digest: d.Digest()}, nil
}

// DHCPReport is what an agent says about its Kea on a heartbeat.
type DHCPReport struct {
	AppliedDigest string
	Status        string
	Detail        string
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
	if s.AppliedDigest == r.AppliedDigest && s.Status == r.Status && s.StatusDetail == r.Detail {
		return nil
	}
	return tx.Model(&tenant.DHCPServer{}).Where("hypervisor_id = ?", s.HypervisorID).
		Updates(map[string]any{
			"applied_digest": r.AppliedDigest, "status": r.Status,
			"status_detail": r.Detail, "status_at": now,
		}).Error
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
// is primary for, and returns how many were kept and how many dropped.
//
// Only the primary is believed. Each lease must be IPv4 inside a block the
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
		if s == nil || s.Role != tenant.DHCPRolePrimary {
			return ErrNotDHCPPrimary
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
