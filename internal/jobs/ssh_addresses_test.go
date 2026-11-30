package jobs

import (
	"testing"

	"github.com/google/uuid"
	"gorm.io/datatypes"

	"github.com/glueops/apiary/internal/models/tenant"
)

// The order SSH tries a machine's addresses in: the operator's override, the
// recorded address, then what the agent reports — IPv4 before IPv6 — with
// nothing tried twice.
func TestSSHAddressesOrder(t *testing.T) {
	db := capacityDB(t)
	bee := tenant.Bee{APIKeyID: uuid.New(), ObservedAddresses: datatypes.JSONSlice[string]{
		"2a01:4f9:2a:1be0::2", "95.216.40.166", "10.212.0.6",
	}}
	if err := db.Create(&bee).Error; err != nil {
		t.Fatal(err)
	}
	hv := tenant.Hypervisor{Address: "2a01:4f9:2a:1be0::2", BeeID: &bee.ID, ManagementAddress: "mgmt.example.net"}
	got := SSHAddresses(db, hv)
	want := "mgmt.example.net,2a01:4f9:2a:1be0::2,95.216.40.166,10.212.0.6"
	if got != want {
		t.Fatalf("got %s\nwant %s", got, want)
	}

	// No agent, no override: the recorded address alone.
	if got := SSHAddresses(db, tenant.Hypervisor{Address: "192.0.2.4"}); got != "192.0.2.4" {
		t.Fatalf("got %q", got)
	}
}
