package fleet

import (
	"context"
	"testing"

	"github.com/google/uuid"

	"github.com/glueops/apiary/internal/models/tenant"
	"github.com/glueops/apiary/internal/service"
)

// A6: when the control plane cannot tell what a host is to DHCP, the heartbeat
// says nothing about DHCP — HOLD — rather than "none", which would stop every
// DHCP server in the estate on a database blip.
func TestAFailedDHCPLookupHolds(t *testing.T) {
	svc := &service.FleetService{} // no tenant resolver: every lookup fails
	sess := &service.BeeSession{Bee: &tenant.Bee{ID: uuid.New()}, OrganizationID: uuid.New()}
	if v := dhcpHeartbeatView(context.Background(), svc, sess); v != nil {
		t.Fatalf("a failed lookup produced %+v; it must leave dhcp out", v)
	}
}
