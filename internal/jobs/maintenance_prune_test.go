package jobs

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/glueops/apiary/internal/models/tenant"
	"github.com/glueops/apiary/internal/repo"
)

// pastRun writes a finished run directly, so its age and outcome are exact.
// Each entry is a node: hypervisor, node status, and whether it ran a task (a
// failure only counts as a strike if it did).
type pastNode struct {
	hv      tenant.Hypervisor
	status  string
	withRun bool
}

func (f *mfleet) pastRun(finished time.Time, status string, nodes ...pastNode) uuid.UUID {
	f.t.Helper()
	r := tenant.MaintenanceRun{
		HiveID: &f.hive.ID, Status: status, Reboot: "if-needed",
		WindowStart: finished.Add(-time.Hour), WindowEnd: finished.Add(3 * time.Hour),
		StartedAt: finished.Add(-time.Hour), FinishedAt: &finished,
	}
	if err := f.db.Create(&r).Error; err != nil {
		f.t.Fatalf("seed run: %v", err)
	}
	for i, n := range nodes {
		row := tenant.MaintenanceRunNode{
			RunID: r.ID, HypervisorID: n.hv.ID, Name: *n.hv.Name, Position: i,
			Status: n.status, FinishedAt: &finished,
		}
		if n.withRun {
			id := uuid.New()
			row.TaskID = &id
		}
		if err := f.db.Create(&row).Error; err != nil {
			f.t.Fatalf("seed node: %v", err)
		}
	}
	return r.ID
}

func (f *mfleet) runExists(id uuid.UUID) bool {
	var n int64
	f.db.Model(&tenant.MaintenanceRun{}).Where("id = ?", id).Count(&n)
	return n == 1
}

const ok, failed, skipped = tenant.MaintenanceNodeSucceeded, tenant.MaintenanceNodeFailed,
	tenant.MaintenanceNodeSkipped

// Old, ordinary history goes; recent history and anything running stays.
func TestPruneDeletesOnlyFinishedRunsPastTheCutoff(t *testing.T) {
	f := newFleet(t, "dc1")
	hv := f.node("hv1")
	now := time.Now().UTC()
	cutoff := now.Add(-180 * 24 * time.Hour)

	old := f.pastRun(cutoff.Add(-48*time.Hour), tenant.MaintenanceRunSucceeded, pastNode{hv, skipped, false})
	oldSuccess := f.pastRun(cutoff.Add(-24*time.Hour), tenant.MaintenanceRunSucceeded, pastNode{hv, ok, true})
	recent := f.pastRun(now.Add(-time.Hour), tenant.MaintenanceRunSucceeded, pastNode{hv, ok, true})

	n, err := PruneMaintenanceRuns(context.Background(), f.db, cutoff)
	if err != nil {
		t.Fatal(err)
	}
	if n != 2 || f.runExists(old) || f.runExists(oldSuccess) {
		t.Fatalf("pruned %d; old=%v oldSuccess=%v, want both old runs gone", n, f.runExists(old), f.runExists(oldSuccess))
	}
	if !f.runExists(recent) {
		t.Fatal("a run inside the retention period was deleted")
	}
	var nodes int64
	f.db.Model(&tenant.MaintenanceRunNode{}).Where("run_id IN ?", []uuid.UUID{old, oldSuccess}).Count(&nodes)
	if nodes != 0 {
		t.Fatalf("%d node rows outlived their run", nodes)
	}
}

// A flagged host is skipped by every window and so produces no newer rows. If
// its old failures were pruned it would be unflagged by the calendar, and
// maintenance would go back to a host nobody looked at.
func TestPruneKeepsARunThatHoldsAStillCountingStrike(t *testing.T) {
	f := newFleet(t, "dc1")
	hv := f.node("hv1")
	now := time.Now().UTC()
	cutoff := now.Add(-180 * 24 * time.Hour)

	first := f.pastRun(cutoff.Add(-72*time.Hour), tenant.MaintenanceRunFailed, pastNode{hv, failed, true})
	second := f.pastRun(cutoff.Add(-48*time.Hour), tenant.MaintenanceRunFailed, pastNode{hv, failed, true})

	before := strikesOf(t, f, hv)
	if _, err := PruneMaintenanceRuns(context.Background(), f.db, cutoff); err != nil {
		t.Fatal(err)
	}
	if !f.runExists(first) || !f.runExists(second) {
		t.Fatal("pruned a run whose failure still counts as a strike")
	}
	if after := strikesOf(t, f, hv); after != before {
		t.Fatalf("strikes changed from %d to %d by pruning", before, after)
	}
}

// Once acknowledged, those failures no longer count, and may go.
func TestPruneDeletesAcknowledgedFailures(t *testing.T) {
	f := newFleet(t, "dc1")
	hv := f.node("hv1")
	now := time.Now().UTC()
	cutoff := now.Add(-180 * 24 * time.Hour)

	run := f.pastRun(cutoff.Add(-48*time.Hour), tenant.MaintenanceRunFailed, pastNode{hv, failed, true})
	f.db.Model(&tenant.Hypervisor{}).Where("id = ?", hv.ID).
		Update("maintenance_acknowledged_at", cutoff.Add(-24*time.Hour))

	if _, err := PruneMaintenanceRuns(context.Background(), f.db, cutoff); err != nil {
		t.Fatal(err)
	}
	if f.runExists(run) {
		t.Fatal("an acknowledged failure was kept forever")
	}
}

// A host's latest success discounts the failures before it. If it went while an
// older failure of the same host survived in a run kept for another host's
// sake, that failure would start counting again.
func TestPruneKeepsAHostsLatestSuccess(t *testing.T) {
	f := newFleet(t, "dc1")
	a, b := f.node("hv1"), f.node("hv2")
	now := time.Now().UTC()
	cutoff := now.Add(-180 * 24 * time.Hour)

	// b failed (old); kept because a's failure in the same run still counts.
	mixed := f.pastRun(cutoff.Add(-72*time.Hour), tenant.MaintenanceRunFailed,
		pastNode{a, failed, true}, pastNode{b, failed, true})
	// b's latest success, after that failure: this is what discounts it.
	bSuccess := f.pastRun(cutoff.Add(-48*time.Hour), tenant.MaintenanceRunSucceeded, pastNode{b, ok, true})

	before := strikesOf(t, f, b)
	if _, err := PruneMaintenanceRuns(context.Background(), f.db, cutoff); err != nil {
		t.Fatal(err)
	}
	if !f.runExists(mixed) {
		t.Fatal("setup: the run holding hv1's live strike must be kept")
	}
	if !f.runExists(bSuccess) {
		t.Fatal("pruned hv2's latest success, which un-discounts its older failure")
	}
	if after := strikesOf(t, f, b); after != before {
		t.Fatalf("hv2's strikes changed from %d to %d by pruning", before, after)
	}
}

func TestPruneNeverTouchesARunningRun(t *testing.T) {
	f := newFleet(t, "dc1")
	hv := f.node("hv1")
	cutoff := time.Now().UTC()
	r := f.pastRun(cutoff.Add(-365*24*time.Hour), tenant.MaintenanceRunRunning, pastNode{hv, skipped, false})
	if _, err := PruneMaintenanceRuns(context.Background(), f.db, cutoff); err != nil {
		t.Fatal(err)
	}
	if !f.runExists(r) {
		t.Fatal("deleted a run that is still running")
	}
}

func strikesOf(t *testing.T, f *mfleet, hv tenant.Hypervisor) int {
	t.Helper()
	s, err := repo.LoadMaintenanceStrikes(context.Background(), f.db, hv.ID)
	if err != nil {
		t.Fatal(err)
	}
	return s[hv.ID].Count
}
