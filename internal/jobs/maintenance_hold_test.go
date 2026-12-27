package jobs

import (
	"strings"
	"testing"
	"time"

	"github.com/glueops/apiary/internal/models/tenant"
)

func held(reason string) nodeOpt {
	return func(hv, _ map[string]any) {
		hv["maintenance_hold_at"] = time.Now().UTC().Add(-24 * time.Hour)
		hv["maintenance_hold_reason"] = reason
	}
}

// A held host is in the run's record, skipped with the operator's reason, and
// never touched: no cordon, no task. The rest of the scope is maintained.
func TestMaintenanceSkipsAHeldHostWithItsReason(t *testing.T) {
	f := newFleet(t, "dc1")
	// Three members, so the quorum gate lets one at a time go.
	fw := f.node("hv1", held("carries the edge firewalls"))
	f.node("hv2")
	f.node("hv3")
	f.window(f.hive)
	f.tick()

	r := f.run()
	if got := statuses(r); got != "hv1=skipped hv2=upgrading hv3=pending" {
		t.Fatalf("got %s", got)
	}
	n := nodeByName(r, "hv1")
	if !strings.HasPrefix(n.Reason, "on maintenance hold since ") ||
		!strings.HasSuffix(n.Reason, ": carries the edge firewalls") {
		t.Fatalf("reason %q does not say it is held, or why", n.Reason)
	}
	if n.TaskID != nil || n.CordonedAt != nil || !f.hv(fw.ID).Schedulable {
		t.Fatal("a held host was touched")
	}

	for range 3 {
		for _, n := range f.run().Nodes {
			if n.Status == tenant.MaintenanceNodeUpgrading {
				f.finishTask(n, tenant.FleetTaskSucceeded, "")
			}
		}
		f.tick()
	}
	if r = f.run(); r.Status != tenant.MaintenanceRunSucceeded {
		t.Fatalf("a hold must not fail the run: %s (%s)", r.Status, r.Error)
	}
}

// The hold is the reason worth reading, even when the agent is also offline.
func TestMaintenanceHoldIsTheReasonGivenFirst(t *testing.T) {
	f := newFleet(t, "dc1")
	f.node("hv1", held("dedicated"), offlineFor(time.Hour))
	f.window(f.hive)
	f.tick()
	if n := nodeByName(f.run(), "hv1"); !strings.HasPrefix(n.Reason, holdPrefix) {
		t.Fatalf("reason %q, want the hold", n.Reason)
	}
}

// Every host on hold is an operator's decision, not maintenance failing to
// reach anything: nothing to do, and not the incomplete warning.
func TestMaintenanceAllHeldIsNothingToDo(t *testing.T) {
	f := newFleet(t, "dc1")
	f.node("hv1", held("firewalls"))
	f.node("hv2", held("firewalls"))
	f.window(f.hive)
	f.tick()

	r := f.run()
	if r.Status != tenant.MaintenanceRunSucceeded {
		t.Fatalf("status %q, want succeeded", r.Status)
	}
	if !strings.Contains(r.Error, "nothing to do: all 2 hypervisor(s) in scope are on maintenance hold") {
		t.Fatalf("message %q", r.Error)
	}
	if len(f.tasks()) != 0 {
		t.Fatal("a fully held scope queued work")
	}
}

// A held host alongside one that could not be reached is still incomplete: the
// unreachable one is a real reason maintenance did not happen.
func TestMaintenanceHeldPlusUnreachableIsStillIncomplete(t *testing.T) {
	f := newFleet(t, "dc1")
	f.node("hv1", held("firewalls"))
	f.node("hv2", offlineFor(time.Hour))
	f.window(f.hive)
	f.tick()
	if r := f.run(); r.Status != tenant.MaintenanceRunIncomplete {
		t.Fatalf("status %q, want incomplete", r.Status)
	}
}

// A hold placed while the run is under way keeps a node that has not started.
func TestMaintenanceHoldPlacedMidRunTakesEffect(t *testing.T) {
	f := newFleet(t, "dc1")
	f.node("hv1")
	hv2 := f.node("hv2")
	f.node("hv3")
	f.window(f.hive)
	f.tick()
	r := f.run()
	if got := statuses(r); got != "hv1=upgrading hv2=pending hv3=pending" {
		t.Fatalf("setup: got %s", got)
	}

	now := time.Now().UTC()
	if err := f.db.Model(&tenant.Hypervisor{}).Where("id = ?", hv2.ID).Updates(map[string]any{
		"maintenance_hold_at": now, "maintenance_hold_reason": "changed our minds",
	}).Error; err != nil {
		t.Fatal(err)
	}
	f.finishTask(nodeByName(r, "hv1"), tenant.FleetTaskSucceeded, "")
	f.tick()

	r = f.run()
	if got := statuses(r); got != "hv1=succeeded hv2=skipped hv3=upgrading" {
		t.Fatalf("got %s", got)
	}
	if n := nodeByName(r, "hv2"); n.TaskID != nil || !strings.Contains(n.Reason, "changed our minds") {
		t.Fatalf("hv2 was touched or the reason is missing: %+v", n)
	}
}

// Dedicated means dedicated: other nodes' guests are never drained onto a held
// host.
func TestMaintenanceNeverDrainsOntoAHeldHost(t *testing.T) {
	f := newFleet(t, "dc1")
	f.node("hv1", guests(2))
	f.node("hv2")
	f.node("hv3", held("firewalls"))
	f.drainWindow(tenant.DrainReturnHome)
	f.tick()
	if s := f.spec(nodeByName(f.run(), "hv1")); strings.Join(s.Targets, ",") != "hv2" {
		t.Fatalf("targets %v, want only hv2", s.Targets)
	}
}

// Even when the window names it as its only target: the node with guests fails
// before anything moves, and says why.
func TestMaintenanceRefusesAHeldHostNamedAsTheDrainTarget(t *testing.T) {
	f := newFleet(t, "dc1")
	f.node("hv1", guests(2))
	fw := f.node("hv3", held("firewalls"))
	f.drainWindow(tenant.DrainReturnHome, fw.ID)
	f.tick()
	n := nodeByName(f.run(), "hv1")
	if n.Status != tenant.MaintenanceNodeFailed || !strings.Contains(n.Reason, "not on maintenance hold") {
		t.Fatalf("hv1 %s: %q", n.Status, n.Reason)
	}
}
