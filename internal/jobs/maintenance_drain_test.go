package jobs

import (
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"gorm.io/datatypes"

	"github.com/glueops/apiary/internal/models/tenant"
	"github.com/glueops/apiary/internal/repo"
)

func guests(n int) nodeOpt {
	return func(hv, _ map[string]any) { hv["observed_guests"] = n }
}

// drainWindow opens a window on the fleet's hive with the given drain mode.
func (f *mfleet) drainWindow(mode string, targets ...uuid.UUID) {
	f.t.Helper()
	s := f.window(f.hive)
	up := map[string]any{"drain_mode": mode}
	if len(targets) > 0 {
		up["drain_targets"] = datatypes.JSONSlice[uuid.UUID](targets)
	}
	if err := f.db.Model(&tenant.MaintenanceSchedule{}).Where("id = ?", s.ID).Updates(up).Error; err != nil {
		f.t.Fatalf("drain window: %v", err)
	}
}

func (f *mfleet) task(n tenant.MaintenanceRunNode) tenant.FleetTask {
	f.t.Helper()
	var t tenant.FleetTask
	if err := f.db.First(&t, "id = ?", *n.TaskID).Error; err != nil {
		f.t.Fatalf("load task: %v", err)
	}
	return t
}

func (f *mfleet) spec(n tenant.MaintenanceRunNode) migrateSpec {
	f.t.Helper()
	var s migrateSpec
	if err := json.Unmarshal(f.task(n).Spec, &s); err != nil {
		f.t.Fatalf("spec: %v", err)
	}
	return s
}

// finishWith ends a node's current task with a migration result.
func (f *mfleet) finishWith(n tenant.MaintenanceRunNode, status string, moves ...tenant.MaintenanceMigration) {
	f.t.Helper()
	res, _ := json.Marshal(migrateResult{Moves: moves})
	if err := f.db.Model(&tenant.FleetTask{}).Where("id = ?", *n.TaskID).
		Updates(map[string]any{"status": status, "finished_at": f.now, "result": datatypes.JSON(res)}).
		Error; err != nil {
		f.t.Fatalf("finish: %v", err)
	}
}

func moved(vmid, to string) tenant.MaintenanceMigration {
	return tenant.MaintenanceMigration{VMID: vmid, Name: "vm" + vmid, Type: "qemu", From: "hv1", To: to, Status: "moved"}
}

// RETURN HOME, end to end: drain out to the other nodes, upgrade, then move each
// guest back one holding host at a time; a guest that cannot go home is left
// running where it is and named on the node, which still succeeds.
func TestMaintenanceDrainReturnHome(t *testing.T) {
	f := newFleet(t, "dc1")
	hv1 := f.node("hv1", guests(2))
	hv2 := f.node("hv2")
	hv3 := f.node("hv3")
	f.drainWindow(tenant.DrainReturnHome)
	f.tick()

	n := nodeByName(f.run(), "hv1")
	if n.Step != tenant.MaintenanceStepDrain || f.task(n).Kind != repo.KindMigrateGuests {
		t.Fatalf("first step %q task %q, want a drain", n.Step, f.task(n).Kind)
	}
	if s := f.spec(n); s.Mode != "out" || strings.Join(s.Targets, ",") != "hv2,hv3" {
		t.Fatalf("drain spec = %+v", s)
	}

	f.finishWith(n, tenant.FleetTaskSucceeded, moved("101", "hv2"), moved("102", "hv3"))
	f.tick()
	n = nodeByName(f.run(), "hv1")
	if n.Step != tenant.MaintenanceStepUpgrade || f.task(n).Kind != repo.KindDistUpgrade {
		t.Fatalf("after the drain: step %q task %q, want the upgrade", n.Step, f.task(n).Kind)
	}
	if len(n.Migrations) != 2 || n.Migrations[0].Direction != "out" {
		t.Fatalf("out moves not recorded: %+v", n.Migrations)
	}

	f.finishTask(n, tenant.FleetTaskSucceeded, "")
	f.now = f.now.Add(time.Minute)
	f.heartbeat(hv1)
	f.tick()
	n = nodeByName(f.run(), "hv1")
	back := f.task(n)
	if n.Step != tenant.MaintenanceStepReturn || back.BeeID != *hv2.BeeID {
		t.Fatalf("after the upgrade: step %q on bee %v, want the return run by hv2", n.Step, back.BeeID)
	}
	if s := f.spec(n); s.Mode != "return" || len(s.Moves) != 1 || s.Moves[0].VMID != "101" || s.Moves[0].To != "hv1" {
		t.Fatalf("return spec = %+v", s)
	}
	if n.Status != tenant.MaintenanceNodeUpgrading {
		t.Fatal("the node was reported done before its guests came home")
	}

	f.finishWith(n, tenant.FleetTaskSucceeded, tenant.MaintenanceMigration{
		VMID: "101", From: "hv2", To: "hv1", Status: "moved"})
	f.tick()
	n = nodeByName(f.run(), "hv1")
	if f.task(n).BeeID != *hv3.BeeID {
		t.Fatal("the second holding host was not asked to move its guest back")
	}
	f.finishWith(n, tenant.FleetTaskSucceeded, tenant.MaintenanceMigration{
		VMID: "102", From: "hv3", To: "hv1", Status: "failed", Reason: "not enough memory on hv1"})
	f.tick()

	n = nodeByName(f.run(), "hv1")
	if n.Status != tenant.MaintenanceNodeSucceeded {
		t.Fatalf("node %s %q, want succeeded with a warning", n.Status, n.Reason)
	}
	if !strings.Contains(n.Reason, "1 guest(s) were not moved back") || !strings.Contains(n.Reason, "vm102 (102) on hv3") {
		t.Fatalf("reason does not name the guest left away: %q", n.Reason)
	}
	if !f.hv(hv1.ID).Schedulable {
		t.Fatal("cordon not handed back after the return")
	}
}

// A drain the agent refuses (an unmovable guest) fails the node before any
// upgrade, and says which guest and why.
func TestMaintenanceDrainRefusalFailsTheNodeBeforeTheUpgrade(t *testing.T) {
	f := newFleet(t, "dc1")
	f.node("hv1", guests(1))
	f.node("hv2")
	f.drainWindow(tenant.DrainReturnHome)
	f.tick()
	n := nodeByName(f.run(), "hv1")
	f.finishWith(n, tenant.FleetTaskFailed, tenant.MaintenanceMigration{VMID: "200", Name: "gpu",
		Status: "refused", Reason: "uses a host device, which cannot be migrated: hostpci0"})
	f.tick()
	n = nodeByName(f.run(), "hv1")
	if n.Status != tenant.MaintenanceNodeFailed ||
		!strings.Contains(n.Reason, "its guests could not be moved off first: gpu (200): uses a host device") {
		t.Fatalf("got %s %q", n.Status, n.Reason)
	}
	var dist int64
	f.db.Model(&tenant.FleetTask{}).Where("kind = ?", repo.KindDistUpgrade).Count(&dist)
	if dist != 0 {
		t.Fatal("upgraded a node whose guests could not be moved off")
	}
}

// ONE-WAY takes the emptiest node first; it needs no drain, and once upgraded it
// is the only place the next node's guests may go.
func TestMaintenanceDrainOneWayStartsEmptyAndDrainsOntoUpgradedNodes(t *testing.T) {
	f := newFleet(t, "dc1")
	full := f.node("hv1", guests(4))
	empty := f.node("hv2")
	f.node("hv3", guests(2))
	f.drainWindow(tenant.DrainOneWay)
	f.tick()

	r := f.run()
	if r.Nodes[0].Name != "hv2" || r.Nodes[len(r.Nodes)-1].Name != "hv1" {
		t.Fatalf("order %s, want emptiest first", statuses(r))
	}
	n := nodeByName(r, "hv2")
	if n.Step != tenant.MaintenanceStepUpgrade {
		t.Fatalf("an empty first node drained (step %q) with nowhere to drain to", n.Step)
	}
	f.finishTask(n, tenant.FleetTaskSucceeded, "")
	f.now = f.now.Add(time.Minute)
	f.heartbeat(empty)
	f.tick()

	next := nodeByName(f.run(), "hv3")
	if next.Step != tenant.MaintenanceStepDrain {
		t.Fatalf("second node step %q, want a drain", next.Step)
	}
	if s := f.spec(next); strings.Join(s.Targets, ",") != "hv2" {
		t.Fatalf("one-way targets %v, want only the node already upgraded", s.Targets)
	}
	_ = full
}

// One-way cannot start on a node that has guests when nothing is upgraded yet.
func TestMaintenanceDrainOneWayRefusesWithNoUpgradedTarget(t *testing.T) {
	f := newFleet(t, "dc1")
	f.node("hv1", guests(3))
	f.node("hv2", guests(1))
	f.drainWindow(tenant.DrainOneWay)
	f.tick()
	n := nodeByName(f.run(), "hv2") // the emptier one goes first
	if n.Status != tenant.MaintenanceNodeFailed || !strings.Contains(n.Reason, "needs an empty node to start from") {
		t.Fatalf("got %s %q", n.Status, n.Reason)
	}
}

// The window's target list narrows where guests may go, and a cordoned node is
// never a target.
func TestMaintenanceDrainHonoursTargetsAndCordons(t *testing.T) {
	f := newFleet(t, "dc1")
	f.node("hv1", guests(1))
	f.node("hv2")
	hv3 := f.node("hv3")
	hv4 := f.node("hv4", func(hv, _ map[string]any) { hv["schedulable"] = false })
	f.drainWindow(tenant.DrainReturnHome, hv3.ID, hv4.ID)
	f.tick()
	if s := f.spec(nodeByName(f.run(), "hv1")); strings.Join(s.Targets, ",") != "hv3" {
		t.Fatalf("targets %v, want only hv3 (listed and not cordoned)", s.Targets)
	}
}

// A drain that fails part-way names the guests it already moved: they are
// running on their targets, not home, and nothing will bring them back.
func TestMaintenanceDrainFailurePartWayNamesTheGuestsLeftAway(t *testing.T) {
	f := newFleet(t, "dc1")
	f.node("hv1", guests(2))
	f.node("hv2")
	f.drainWindow(tenant.DrainReturnHome)
	f.tick()
	n := nodeByName(f.run(), "hv1")
	f.finishWith(n, tenant.FleetTaskFailed, moved("101", "hv2"),
		tenant.MaintenanceMigration{VMID: "102", Name: "vm102", Status: "failed", Reason: "migration aborted"})
	f.tick()
	n = nodeByName(f.run(), "hv1")
	if n.Status != tenant.MaintenanceNodeFailed ||
		!strings.Contains(n.Reason, "already moved and still running elsewhere: vm101 (101) on hv2") {
		t.Fatalf("got %s %q", n.Status, n.Reason)
	}
}
