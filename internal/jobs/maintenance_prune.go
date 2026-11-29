package jobs

import (
	"context"
	"time"

	"gorm.io/gorm"

	"github.com/glueops/apiary/internal/models/tenant"
)

// PruneMaintenanceRuns deletes finished runs that ended before cutoff, with
// their node rows (ON DELETE CASCADE). It returns how many runs went.
//
// AGE ALONE IS NOT ENOUGH, because a run's node rows are not only history:
// strikes are DERIVED from them (repo.LoadMaintenanceStrikes). A host is
// flagged after two failed upgrades with no success between them, counted from
// its last success and its last acknowledgement. Deleting by age would change
// that answer silently, in two ways, so two kinds of run are kept regardless:
//
//   - one holding a failure that still counts as a strike. A flagged host is
//     skipped by every window, so it produces no newer rows; pruning its old
//     failure would quietly unflag it after the retention period and send
//     maintenance back to a host nobody looked at.
//   - one holding a host's most recent success. That row is what discounts the
//     failures before it; with it gone, an older failure that survived in a
//     kept run would start counting again.
//
// A running run is never touched, nor one without a finish time.
func PruneMaintenanceRuns(ctx context.Context, db *gorm.DB, cutoff time.Time) (int64, error) {
	res := db.WithContext(ctx).Exec(`
DELETE FROM maintenance_runs r
WHERE r.status <> ?
  AND r.finished_at IS NOT NULL
  AND r.finished_at < ?
  AND NOT EXISTS (
    -- a failure that still counts as a strike
    SELECT 1 FROM maintenance_run_nodes n
    JOIN hypervisors h ON h.id = n.hypervisor_id
    WHERE n.run_id = r.id
      AND n.status = ? AND n.task_id IS NOT NULL AND n.finished_at IS NOT NULL
      AND n.finished_at > coalesce(h.maintenance_acknowledged_at, '-infinity'::timestamptz)
      AND n.finished_at > coalesce((SELECT max(s.finished_at) FROM maintenance_run_nodes s
            WHERE s.hypervisor_id = n.hypervisor_id AND s.status = ?), '-infinity'::timestamptz)
  )
  AND NOT EXISTS (
    -- a host's most recent success
    SELECT 1 FROM maintenance_run_nodes n
    WHERE n.run_id = r.id AND n.status = ?
      AND n.finished_at = (SELECT max(s.finished_at) FROM maintenance_run_nodes s
            WHERE s.hypervisor_id = n.hypervisor_id AND s.status = ?)
  )`,
		tenant.MaintenanceRunRunning, cutoff,
		tenant.MaintenanceNodeFailed, tenant.MaintenanceNodeSucceeded,
		tenant.MaintenanceNodeSucceeded, tenant.MaintenanceNodeSucceeded)
	return res.RowsAffected, res.Error
}
