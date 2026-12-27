package service

import (
	"context"
	"slices"
	"time"

	"github.com/glueops/apiary/internal/models/tenant"
	"github.com/glueops/apiary/internal/repo"
)

// DesiredDHCPFor says what the host running this bee is to DHCP, and for a
// primary, what it should serve.
//
// An error means HOLD: the caller leaves DHCP out of the heartbeat, and the
// agent keeps whatever Kea is running. Role "none" comes back only from a
// lookup that succeeded and found the host serves no network.
func (s *FleetService) DesiredDHCPFor(ctx context.Context, sess *BeeSession) (*repo.DHCPAssignment, error) {
	if sess == nil || sess.Bee == nil {
		return nil, repo.ErrBeeNotFound
	}
	db, err := s.dbFor(ctx, sess.OrganizationID.String())
	if err != nil {
		return nil, err
	}
	return repo.DHCPAssignmentForBee(ctx, db, sess.Bee.ID, time.Now())
}

// RecordDHCPReport stores what an agent says about its Kea. An agent that
// said nothing — an older one — changes nothing, and neither does a status
// this server does not know.
func (s *FleetService) RecordDHCPReport(ctx context.Context, sess *BeeSession, r repo.DHCPReport) error {
	if sess == nil || sess.Bee == nil {
		return repo.ErrBeeNotFound
	}
	if r.Status == "" || !slices.Contains(tenant.DHCPStatuses, r.Status) {
		return nil
	}
	if r.HAState != "" && !slices.Contains(tenant.DHCPHAStates, r.HAState) {
		r.HAState = ""
	}
	db, err := s.dbFor(ctx, sess.OrganizationID.String())
	if err != nil {
		return err
	}
	return repo.RecordDHCPReport(ctx, db, sess.Bee.ID, r, time.Now())
}

// SetDHCPHACert stores the HA certificate an agent made for its own server.
func (s *FleetService) SetDHCPHACert(ctx context.Context, sess *BeeSession, certPEM string) (string, error) {
	if sess == nil || sess.Bee == nil {
		return "", repo.ErrBeeNotFound
	}
	db, err := s.dbFor(ctx, sess.OrganizationID.String())
	if err != nil {
		return "", err
	}
	return repo.SetDHCPHACert(ctx, db, sess.Bee.ID, certPEM, time.Now())
}

// ReplaceDHCPLeases stores the leases a serving DHCP server reports.
func (s *FleetService) ReplaceDHCPLeases(
	ctx context.Context, sess *BeeSession, leases []repo.DHCPLeaseReport,
) (kept, dropped int, err error) {
	if sess == nil || sess.Bee == nil {
		return 0, 0, repo.ErrBeeNotFound
	}
	db, err := s.dbFor(ctx, sess.OrganizationID.String())
	if err != nil {
		return 0, 0, err
	}
	return repo.ReplaceDHCPLeases(ctx, db, sess.Bee.ID, leases, time.Now())
}
