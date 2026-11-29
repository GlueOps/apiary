package jobs

import (
	"context"
	"testing"

	"github.com/google/uuid"
	"gorm.io/datatypes"
	"gorm.io/gorm"

	"github.com/glueops/apiary/internal/models/tenant"
)

// dualStackAgent is a machine enrolled by hand on a dual-stack host: recorded
// under the IPv6 its agent dialled out from, in no hive, with an agent that
// reports its node name, its cluster, and every address it has.
func dualStackAgent(t *testing.T, db *gorm.DB, cluster, node, v4, v6 string) tenant.Hypervisor {
	t.Helper()
	bee := tenant.Bee{APIKeyID: uuid.New(), ObservedCluster: cluster, ObservedNode: node,
		ObservedAddresses: datatypes.JSONSlice[string]{v4, v6}}
	if err := db.Create(&bee).Error; err != nil {
		t.Fatal(err)
	}
	mid := uuid.NewString()
	hv := tenant.Hypervisor{Address: v6, BeeID: &bee.ID, MachineID: &mid}
	if err := db.Create(&hv).Error; err != nil {
		t.Fatal(err)
	}
	return hv
}

func identityDeps(db *gorm.DB, cluster string, rows []tenant.ResourceRow, addrs map[string]string) CapacitySyncDeps {
	d := syncDepsWithAddresses(db, rows, addrs)
	d.ClusterIdentity = func(context.Context, uuid.UUID, uuid.UUID) (string, bool, error) {
		return cluster, true, nil
	}
	return d
}

func uniq(prefix string) string { return prefix + "-" + uuid.NewString()[:8] }

// The production case: the cluster lists the node under its IPv4, the agent's
// record holds its IPv6. The agent's own report — its node name in this
// cluster — is what recognises it, so the sync adopts it instead of creating
// an agentless second record.
func TestSyncAdoptsADualStackAgentByItsReportedNodeName(t *testing.T) {
	db := capacityDB(t)
	cluster, node := uniq("dc"), uniq("hel-hv03")
	hive := tenant.Hive{Name: cluster}
	if err := db.Create(&hive).Error; err != nil {
		t.Fatal(err)
	}
	agent := dualStackAgent(t, db, cluster, node, "95.216.40.166", "2a01:4f9:2a:1be0::2")

	rows := []tenant.ResourceRow{{Type: "node", Node: node, Status: "online", CPUCores: 8, MemBytes: 64 << 30}}
	if _, err := SyncHiveCapacity(context.Background(),
		identityDeps(db, cluster, rows, map[string]string{node: "95.216.40.166"}), uuid.New(), hive.ID); err != nil {
		t.Fatal(err)
	}
	var members []tenant.Hypervisor
	db.Where("hive_id = ?", hive.ID).Find(&members)
	if len(members) != 1 || members[0].ID != agent.ID || members[0].BeeID == nil {
		t.Fatalf("got %d rows (want exactly the agent's record, enrolled): %+v", len(members), members)
	}
}

// The node's cluster address among the agent's own addresses is enough too.
func TestSyncAdoptsByAnyReportedAddress(t *testing.T) {
	db := capacityDB(t)
	cluster, node := uniq("dc"), uniq("hv")
	hive := tenant.Hive{Name: cluster}
	db.Create(&hive)
	// Reports no node name (an older agent, or not yet in the cluster).
	agent := dualStackAgent(t, db, "", "", "198.51.100.20", "2001:db8::20")
	rows := []tenant.ResourceRow{{Type: "node", Node: node, Status: "online", CPUCores: 4, MemBytes: 8 << 30}}
	if _, err := SyncHiveCapacity(context.Background(),
		identityDeps(db, cluster, rows, map[string]string{node: "198.51.100.20"}), uuid.New(), hive.ID); err != nil {
		t.Fatal(err)
	}
	var got tenant.Hypervisor
	if err := db.Where("hive_id = ? AND name = ?", hive.ID, node).First(&got).Error; err != nil {
		t.Fatal(err)
	}
	if got.ID != agent.ID {
		t.Fatal("matched by none of the agent's addresses")
	}
}

// A node name alone is not evidence: pve1 exists in many clusters. An agent
// reporting the same node name in ANOTHER cluster is not this node.
func TestSyncDoesNotAdoptBySameNodeNameInAnotherCluster(t *testing.T) {
	db := capacityDB(t)
	cluster, node := uniq("dc"), uniq("pve1")
	hive := tenant.Hive{Name: cluster}
	db.Create(&hive)
	other := dualStackAgent(t, db, uniq("elsewhere"), node, "203.0.113.30", "2001:db8::30")
	rows := []tenant.ResourceRow{{Type: "node", Node: node, Status: "online", CPUCores: 4, MemBytes: 8 << 30}}
	if _, err := SyncHiveCapacity(context.Background(),
		identityDeps(db, cluster, rows, map[string]string{node: "192.0.2.30"}), uuid.New(), hive.ID); err != nil {
		t.Fatal(err)
	}
	var reloaded tenant.Hypervisor
	db.First(&reloaded, "id = ?", other.ID)
	if reloaded.HiveID != nil {
		t.Fatal("adopted another cluster's node because the names matched")
	}
}

// The duplicate that already exists: an agentless row the sync created for the
// node earlier, beside the agent's record. The next sync folds them into the
// agent's record and keeps the operator's cordon decision.
func TestSyncMergesAnExistingDuplicateIntoTheAgentsRecord(t *testing.T) {
	db := capacityDB(t)
	cluster, node := uniq("dc"), uniq("hel-hv05")
	hive := tenant.Hive{Name: cluster}
	db.Create(&hive)
	dup := machine(hive.ID, node)
	dup.Address = "95.216.40.47"
	dup.Schedulable = true // an operator uncordoned "the node"
	if err := db.Create(&dup).Error; err != nil {
		t.Fatal(err)
	}
	agent := dualStackAgent(t, db, cluster, node, "95.216.40.47", "2a01:4f9:2b:2a0a::2")

	rows := []tenant.ResourceRow{{Type: "node", Node: node, Status: "online", CPUCores: 8, MemBytes: 64 << 30}}
	if _, err := SyncHiveCapacity(context.Background(),
		identityDeps(db, cluster, rows, map[string]string{node: "95.216.40.47"}), uuid.New(), hive.ID); err != nil {
		t.Fatal(err)
	}
	var members []tenant.Hypervisor
	db.Where("hive_id = ?", hive.ID).Find(&members)
	if len(members) != 1 || members[0].ID != agent.ID {
		t.Fatalf("got %d rows, want only the agent's record", len(members))
	}
	if !members[0].Schedulable {
		t.Error("the merge dropped the operator's uncordon")
	}
	if members[0].ObservedCPUTotal != 8 {
		t.Error("the merged record did not receive this sync's observations")
	}
	var gone int64
	db.Model(&tenant.Hypervisor{}).Where("id = ?", dup.ID).Count(&gone)
	if gone != 0 {
		t.Fatal("the duplicate is still there")
	}
}

// Placements are never moved behind anyone's back: a duplicate holding one is
// left alone.
func TestSyncDoesNotMergeADuplicateThatHoldsPlacements(t *testing.T) {
	db := capacityDB(t)
	hive, pool, dup := ledgerFixture(t, db) // dup: the agentless "hv1" row in hive
	db.Model(&tenant.Hypervisor{}).Where("id = ?", dup.ID).Update("address", "192.0.2.77")
	placedGuest(t, db, hive.ID, pool.ID, dup.ID, 101, tenant.PlacementActive)
	agent := dualStackAgent(t, db, hive.Name, "hv1", "192.0.2.77", "2001:db8::77")

	rows := []tenant.ResourceRow{{Type: "node", Node: "hv1", Status: "online", CPUCores: 2, MemBytes: 4 << 30}}
	if _, err := SyncHiveCapacity(context.Background(),
		identityDeps(db, hive.Name, rows, map[string]string{"hv1": "192.0.2.77"}), uuid.New(), hive.ID); err != nil {
		t.Fatal(err)
	}
	var stillThere int64
	db.Model(&tenant.Hypervisor{}).Where("id = ?", dup.ID).Count(&stillThere)
	var reloaded tenant.Hypervisor
	db.First(&reloaded, "id = ?", agent.ID)
	if stillThere != 1 || reloaded.HiveID != nil {
		t.Fatal("merged a duplicate that holds placements")
	}
}
