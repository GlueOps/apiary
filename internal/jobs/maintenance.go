package jobs

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"sort"
	"strings"
	"time"

	"github.com/google/uuid"
	"gorm.io/datatypes"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"github.com/glueops/apiary/internal/models/tenant"
	"github.com/glueops/apiary/internal/repo"
)

// MaintenanceConfig is what the driver needs to know about the rest of the
// fleet's timing.
type MaintenanceConfig struct {
	// ObservationMaxAge is the upgrade gate's staleness bound.
	ObservationMaxAge time.Duration
	// OnlineGrace is how long after a heartbeat an agent still counts as online.
	OnlineGrace time.Duration
	// ExpectedDown is what each node declares before it reboots.
	ExpectedDown time.Duration
	// NodeDeadline is how long one node's turn may take, from queueing its
	// upgrade to being back, before the run stops on it.
	NodeDeadline time.Duration
	// RunRetention is how long a finished run is kept; zero keeps them all.
	// See PruneMaintenanceRuns for what is kept regardless.
	RunRetention time.Duration
	// AgentVersion and AgentDigests are the agent build this control plane
	// ships. A node whose agent runs anything else has it upgraded as the first
	// step of its turn. Empty AgentDigests (a build with no embedded agents)
	// skips that step.
	AgentVersion string
	AgentDigests map[string]bool
}

// DefaultMaintenanceConfig fills what a caller left zero.
func (c MaintenanceConfig) withDefaults() MaintenanceConfig {
	if c.OnlineGrace <= 0 {
		c.OnlineGrace = 90 * time.Second
	}
	if c.ExpectedDown <= 0 {
		c.ExpectedDown = 15 * time.Minute
	}
	if c.NodeDeadline <= 0 {
		// The declared downtime plus room for apt-get and for the host to boot
		// and report. A deadline that merely equals the declaration reads every
		// slow boot as a failure.
		c.NodeDeadline = c.ExpectedDown + 45*time.Minute
	}
	return c
}

// AdvanceMaintenance is one tick of scheduled maintenance for one organization:
// start every run whose window has opened, then move every running run forward.
//
// Database work only, and bounded — a node's turn is a task handed to its agent,
// not something this waits on — so it runs inline in the tick rather than as a
// job per run.
func AdvanceMaintenance(ctx context.Context, db *gorm.DB, cfg MaintenanceConfig, now time.Time) error {
	cfg = cfg.withDefaults()
	var errs []error

	var schedules []tenant.MaintenanceSchedule
	if err := db.WithContext(ctx).Where("enabled").Find(&schedules).Error; err != nil {
		return fmt.Errorf("maintenance: list schedules: %w", err)
	}
	for _, s := range schedules {
		open, ok := s.WindowAt(now)
		if !ok || (s.LastWindowAt != nil && s.LastWindowAt.Equal(open)) {
			continue
		}
		if _, err := StartMaintenanceRun(ctx, db, s, open, now); err != nil &&
			!errors.Is(err, ErrMaintenanceScopeBusy) &&
			!errors.Is(err, ErrMaintenanceWindowSuperseded) {
			errs = append(errs, fmt.Errorf("schedule %s: %w", s.ID, err))
		}
	}

	var runs []tenant.MaintenanceRun
	if err := db.WithContext(ctx).Where("status = ?", tenant.MaintenanceRunRunning).
		Find(&runs).Error; err != nil {
		return errors.Join(append(errs, fmt.Errorf("maintenance: list runs: %w", err))...)
	}
	for _, r := range runs {
		if err := advanceRun(ctx, db, cfg, r.ID, now); err != nil {
			// One run failing to advance must not hold up another scope's.
			errs = append(errs, fmt.Errorf("run %s: %w", r.ID, err))
		}
	}
	return errors.Join(errs...)
}

// ErrMaintenanceScopeBusy is a window opening while its scope already has a
// run in progress. The window is not consumed: the next tick tries again, so a
// run that finishes inside the window lets this one start.
var ErrMaintenanceScopeBusy = errors.New("this scope already has a maintenance run in progress")

// ErrMaintenanceWindowSuperseded is a window consumed without a run, because a
// run on its scope ended after it opened. See StartMaintenanceRun.
var ErrMaintenanceWindowSuperseded = errors.New(
	"a run on this scope ended after the window opened, so the window does not run")

// consumeWindow marks a window's opening as had. A one-off window has happened
// once it has opened: disabled rather than deleted, so the record of it stays
// beside its runs.
func consumeWindow(tx *gorm.DB, s tenant.MaintenanceSchedule, open time.Time) error {
	updates := map[string]any{"last_window_at": open}
	if s.Kind == tenant.MaintenanceOnce {
		updates["enabled"] = false
	}
	return tx.Model(&tenant.MaintenanceSchedule{}).Where("id = ?", s.ID).Updates(updates).Error
}

// StartMaintenanceRun starts a run for a schedule's window.
//
// ONE RUN PER SCOPE, held by a transaction-scoped advisory lock on the scope
// rather than by an index: two schedules on one cluster opening at the same
// minute would otherwise each start a run, and two runs each taking "one node
// at a time" is two nodes at a time. The lock serialises the check and the
// insert, so the second waits and then sees the first.
//
// The node list is SNAPSHOTTED here, in a stable order, so what the run will
// touch is visible from its first moment. Whether each node is still eligible is
// decided again at its own turn.
func StartMaintenanceRun(
	ctx context.Context, db *gorm.DB, s tenant.MaintenanceSchedule, open, now time.Time,
) (*tenant.MaintenanceRun, error) {
	var run, superseded *tenant.MaintenanceRun
	err := db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Exec("SELECT pg_advisory_xact_lock(hashtext(?))",
			maintenanceScopeKey(s.HiveID)).Error; err != nil {
			return err
		}
		// Re-read under the lock: another tick may have taken this window, or
		// the schedule may have been disabled or deleted, since it was listed.
		var cur tenant.MaintenanceSchedule
		if err := tx.First(&cur, "id = ?", s.ID).Error; err != nil {
			return err
		}
		if !cur.Enabled || (cur.LastWindowAt != nil && cur.LastWindowAt.Equal(open)) {
			return ErrMaintenanceScopeBusy
		}

		var active int64
		if err := scopeWhere(tx.Model(&tenant.MaintenanceRun{}), cur.HiveID).
			Where("status = ?", tenant.MaintenanceRunRunning).Count(&active).Error; err != nil {
			return err
		}
		if active > 0 {
			return ErrMaintenanceScopeBusy
		}

		// A WAITING WINDOW DOES NOT OUTLIVE A RUN THAT ENDED AFTER IT OPENED.
		// It is consumed, not started, when a run on this scope either started
		// inside it (the scope was maintained during this window already) or was
		// stopped or failed after it opened. Without this, stopping a run, or a
		// run failing on a node, was followed within a minute by whichever other
		// window was waiting on the scope — and clicking Run now twice was enough
		// to make one. The next opening of a recurring window runs as normal.
		var supersededBy tenant.MaintenanceRun
		if err := scopeWhere(tx.Model(&tenant.MaintenanceRun{}), cur.HiveID).
			Where("status <> ?", tenant.MaintenanceRunRunning).
			Where("started_at >= ? OR (status IN ? AND finished_at >= ?)", open,
				[]string{tenant.MaintenanceRunStopped, tenant.MaintenanceRunFailed}, open).
			Order("finished_at DESC").Limit(1).Find(&supersededBy).Error; err != nil {
			return err
		}
		if supersededBy.ID != uuid.Nil {
			superseded = &supersededBy
			return consumeWindow(tx, cur, open)
		}

		var hvs []tenant.Hypervisor
		// LEAST RECENTLY MAINTAINED FIRST. With a node limit, ordering by name
		// would have every window work the same first N machines and never reach
		// the rest; this way the next window starts where the last one stopped.
		// Never-maintained machines go first, and name breaks ties so the order is
		// stable and readable.
		q := tx.Model(&tenant.Hypervisor{}).Select("hypervisors.*").
			Joins(`LEFT JOIN (SELECT hypervisor_id, max(finished_at) AS last_ok
				FROM maintenance_run_nodes WHERE status = ? GROUP BY hypervisor_id) m
				ON m.hypervisor_id = hypervisors.id`, tenant.MaintenanceNodeSucceeded)
		if cur.HiveID != nil {
			q = q.Where("hypervisors.hive_id = ?", *cur.HiveID)
		} else {
			// The standalone pool is machines that are FINISHED arriving and in no
			// cluster. One still being onboarded has no agent to hand work to.
			q = q.Where("hypervisors.hive_id IS NULL AND hypervisors.provisioning_state = ?",
				"provisioned")
		}
		if err := q.Order("m.last_ok ASC NULLS FIRST, coalesce(hypervisors.name, " +
			"hypervisors.address), hypervisors.id").Find(&hvs).Error; err != nil {
			return err
		}

		run = &tenant.MaintenanceRun{
			ScheduleID: &cur.ID, HiveID: cur.HiveID, Standalone: cur.Standalone,
			Status: tenant.MaintenanceRunRunning, Reboot: cur.Reboot,
			MaintenanceBudget: cur.MaintenanceBudget,
			MaintenanceDrain:  cur.MaintenanceDrain,
			WindowStart:       open, WindowEnd: open.Add(cur.Duration()), StartedAt: now,
		}
		if cur.DrainMode == tenant.DrainOneWay {
			// EMPTIEST FIRST. One-way moves guests only onto nodes this run has
			// already upgraded, so it has to start where there is least to move —
			// ideally nothing — and every node it finishes widens the room for the
			// next. Stable, so least-recently-maintained still breaks ties.
			sort.SliceStable(hvs, func(i, j int) bool {
				return hvs[i].ObservedGuests < hvs[j].ObservedGuests
			})
		}
		if err := tx.Create(run).Error; err != nil {
			return err
		}
		for i, hv := range hvs {
			n := tenant.MaintenanceRunNode{
				RunID: run.ID, HypervisorID: hv.ID, Name: hypervisorLabel(hv),
				Position: i, Status: tenant.MaintenanceNodePending,
			}
			if err := tx.Create(&n).Error; err != nil {
				return err
			}
			run.Nodes = append(run.Nodes, n)
		}
		return consumeWindow(tx, cur, open)
	})
	if err != nil {
		return nil, err
	}
	if superseded != nil {
		slog.WarnContext(ctx, "a maintenance window was consumed without running: a run on its "+
			"scope ended after the window opened",
			"schedule_id", s.ID, "window", open, "superseded_by", superseded.ID,
			"superseding_status", superseded.Status)
		return nil, ErrMaintenanceWindowSuperseded
	}
	recordSystemAudit(ctx, db, run.ID, tenant.AuditMaintenanceStart, run.HiveID, map[string]any{
		"run_id": run.ID.String(), "schedule_id": s.ID.String(), "nodes": len(run.Nodes),
		"max_nodes_per_run": run.MaxNodesPerRun, "maintenance_pct": run.MaintenancePct,
	})
	return run, nil
}

// advanceRun moves one run forward by as much as can be decided now.
//
// Under a row lock on the run, so a stop requested through the API and a tick
// cannot interleave half-way through a node's transition.
func advanceRun(ctx context.Context, db *gorm.DB, cfg MaintenanceConfig, runID uuid.UUID, now time.Time) error {
	d := &runDriver{db: db, cfg: cfg, now: now}
	err := db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		d.tx = tx
		var run tenant.MaintenanceRun
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
			First(&run, "id = ?", runID).Error; err != nil {
			return err
		}
		if tenant.MaintenanceRunIsTerminal(run.Status) {
			return nil
		}
		d.run = &run
		var nodes []tenant.MaintenanceRunNode
		if err := tx.Where("run_id = ?", run.ID).Order("position").Find(&nodes).Error; err != nil {
			return err
		}
		if run.HiveID != nil {
			d.hive = &tenant.Hive{}
			if err := tx.First(d.hive, "id = ?", *run.HiveID).Error; err != nil {
				return err
			}
		}

		for i := range nodes {
			if nodes[i].Status != tenant.MaintenanceNodeUpgrading {
				continue
			}
			// ONE AT A TIME: while a node is in flight nothing else is started,
			// whatever the window or a stop request says. A node that finishes
			// failed is weighed against the budget below, before anything else.
			done, err := d.checkInFlight(ctx, &nodes[i])
			if err != nil || !done {
				return err
			}
		}

		// N, the planned size the budget is a share of. Fixed for the run: the
		// snapshot does not change, and the limit was copied when it started.
		planned := run.PlannedSize(len(nodes))
		for i := range nodes {
			if nodes[i].Status != tenant.MaintenanceNodePending {
				continue
			}
			worked, failed, last := tally(nodes)
			// THE BUDGET COMES FIRST. A run that has failed more than it may has
			// failed, whatever else is true; a stop or a closing window must not
			// relabel it.
			if failed > 0 && run.Exceeded(failed, planned) {
				return d.finish(nodes, tenant.MaintenanceRunFailed,
					budgetError(run.MaintenanceBudget, failed, planned, last, false),
					"the run stopped after "+last.Name+" failed")
			}
			switch {
			case run.StopRequested:
				return d.finish(nodes, tenant.MaintenanceRunStopped, "stopped by an operator",
					"the run was stopped before its turn")
			case !now.Before(run.WindowEnd):
				// A node already in flight is allowed to finish past the window —
				// a reboot cannot be taken back — but no new one starts.
				return d.finish(nodes, tenant.MaintenanceRunExpired,
					"the window closed with nodes still to do",
					"the window closed before its turn")
			case worked >= planned:
				return d.finishWorked(nodes, failed, planned, last, fmt.Sprintf(
					"left for the next window: this run's limit of %d node(s) was reached", planned))
			}
			if failed > 0 && d.hive != nil {
				// CARRYING ON PAST A FAILURE NEEDS A SPARE VOTE. The failed node may
				// still be down, and the gate only asks that quorum survives one more
				// loss. Before taking a further node down after a failure, there must
				// be a vote left over for an unrelated failure during its reboot.
				ok, down, members, err := repo.HiveKeepsASpareVote(ctx, tx, d.hive.ID,
					nodes[i].HypervisorID, now)
				if err != nil {
					return err
				}
				if !ok {
					why := fmt.Sprintf("after %d failure(s), the cluster has no vote to spare: "+
						"%d node(s), %d of the others not observed up", failed, members, len(down))
					if len(down) > 0 {
						why += " (" + strings.Join(down, ", ") + ")"
					}
					return d.finish(nodes, tenant.MaintenanceRunFailed,
						budgetError(run.MaintenanceBudget, failed, planned, last, true)+"; "+why,
						"not started: "+why)
				}
			}
			started, err := d.startNode(ctx, &nodes[i])
			if err != nil {
				return err
			}
			if started {
				return nil
			}
			// Skipped, or refused by the gate and so failed: either way nothing is
			// in flight, so move on in this same tick. A refusal is weighed against
			// the budget at the top of the next iteration.
		}
		_, failed, last := tally(nodes)
		return d.finishWorked(nodes, failed, planned, last, "")
	})
	if err != nil {
		return err
	}
	// Written after the commit, so the trail never records a transition that
	// was rolled back.
	for _, a := range d.audits {
		a(ctx)
	}
	return nil
}

type runDriver struct {
	// db is the connection the audit trail is written through once tx has
	// committed; tx is the run's own transaction.
	db     *gorm.DB
	tx     *gorm.DB
	cfg    MaintenanceConfig
	run    *tenant.MaintenanceRun
	hive   *tenant.Hive
	now    time.Time
	audits []func(context.Context)
}

func (d *runDriver) saveNode(n *tenant.MaintenanceRunNode) error {
	return d.tx.Model(&tenant.MaintenanceRunNode{}).Where("id = ?", n.ID).Updates(map[string]any{
		"status": n.Status, "reason": n.Reason, "task_id": n.TaskID, "step": n.Step,
		"migrations":  n.Migrations,
		"cordoned_at": n.CordonedAt, "restored": n.Restored,
		"started_at": n.StartedAt, "deadline": n.Deadline, "finished_at": n.FinishedAt,
	}).Error
}

// finish ends the run, marking every node that never had its turn skipped.
func (d *runDriver) finish(nodes []tenant.MaintenanceRunNode, status, why, pendingReason string) error {
	for i := range nodes {
		if nodes[i].Status != tenant.MaintenanceNodePending {
			continue
		}
		nodes[i].Status = tenant.MaintenanceNodeSkipped
		nodes[i].Reason = pendingReason
		if err := d.saveNode(&nodes[i]); err != nil {
			return err
		}
	}
	now := d.now
	runID, hiveID := d.run.ID, d.run.HiveID
	// A run that did not do what it was for is not an OK on the trail, and is
	// said in the log too: nobody is watching the page at 03:00.
	outcome := tenant.AuditOutcomeOK
	if status == tenant.MaintenanceRunFailed || status == tenant.MaintenanceRunExpired ||
		status == tenant.MaintenanceRunIncomplete {
		outcome = tenant.AuditOutcomeFailed
	}
	d.audits = append(d.audits, func(ctx context.Context) {
		if outcome != tenant.AuditOutcomeOK {
			slog.WarnContext(ctx, "a maintenance run ended without finishing",
				"run_id", runID, "status", status, "error", why)
		}
		recordSystemAuditOutcome(ctx, d.db, runID, tenant.AuditMaintenanceFinish, hiveID, outcome,
			map[string]any{"run_id": runID.String(), "status": status, "error": why})
	})
	return d.tx.Model(&tenant.MaintenanceRun{}).Where("id = ?", d.run.ID).Updates(map[string]any{
		"status": status, "error": why, "finished_at": now,
	}).Error
}

// tally counts the nodes a run has worked — started, whatever came of it — and
// those that failed, with the most recent failure.
func tally(nodes []tenant.MaintenanceRunNode) (worked, failed int, last tenant.MaintenanceRunNode) {
	for _, n := range nodes {
		switch n.Status {
		case tenant.MaintenanceNodeUpgrading, tenant.MaintenanceNodeSucceeded:
			worked++
		case tenant.MaintenanceNodeFailed:
			worked++
			failed++
			if last.FinishedAt == nil || (n.FinishedAt != nil && !n.FinishedAt.Before(*last.FinishedAt)) {
				last = n
			}
		}
	}
	return worked, failed, last
}

// budgetError says why a run with failures ended. A single failure under the
// default budget reads as it always has: the node and what went wrong with it.
func budgetError(b tenant.MaintenanceBudget, failed, planned int, last tenant.MaintenanceRunNode,
	within bool) string {
	if b.MaintenancePct == 0 && failed == 1 {
		return fmt.Sprintf("%s did not complete: %s", last.Name, last.Reason)
	}
	verdict := fmt.Sprintf("more than the %d%% failure budget allows", b.MaintenancePct)
	if within {
		verdict = fmt.Sprintf("within the %d%% failure budget", b.MaintenancePct)
	}
	return fmt.Sprintf("%d of %d node(s) failed, %s; the last was %s: %s",
		failed, planned, verdict, last.Name, last.Reason)
}

// finishWorked ends a run that ran out of nodes to work, or reached its node
// limit. With any failure it is a FAILED run, even within the budget: the
// budget decides whether the run carries on, not whether a failed node counts.
// A run that rebooted a node which did not come back must not read as a success
// on the page or the trail.
//
// A run that upgraded NOTHING is not a success either, and not a failure: it
// ends incomplete. Every node skipped —
// agents restarting after an agent upgrade, all offline, all flagged — used to
// finish "succeeded" with "0 of 5 upgraded", which reads as a maintained cluster
// when not one host was touched.
func (d *runDriver) finishWorked(nodes []tenant.MaintenanceRunNode, failed, planned int,
	last tenant.MaintenanceRunNode, pendingReason string) error {
	// EVERY NODE ON HOLD IS NOTHING TO DO, not an incomplete run. Incomplete
	// warns that something stopped maintenance reaching hosts it should have
	// reached; here an operator decided, per host, that it must not. Warning
	// about that every window would teach people to ignore the warning.
	if allHeld(nodes) {
		return d.finish(nodes, tenant.MaintenanceRunSucceeded, fmt.Sprintf(
			"nothing to do: all %d hypervisor(s) in scope are on maintenance hold", len(nodes)),
			pendingReason)
	}
	if worked, _, _ := tally(nodes); worked == 0 && len(nodes) > 0 {
		return d.finish(nodes, tenant.MaintenanceRunIncomplete, nothingUpgraded(nodes), pendingReason)
	}
	if failed == 0 {
		return d.finish(nodes, tenant.MaintenanceRunSucceeded, "", pendingReason)
	}
	return d.finish(nodes, tenant.MaintenanceRunFailed,
		budgetError(d.run.MaintenanceBudget, failed, planned, last, true), pendingReason)
}

// holdPrefix starts the skip reason of a node on maintenance hold. allHeld
// reads it back, so the two must not drift: both use this constant.
const holdPrefix = "on maintenance hold"

// holdReason is why a held machine is skipped, or "" when it is not held.
func holdReason(hv tenant.Hypervisor) string {
	if hv.MaintenanceHoldAt == nil {
		return ""
	}
	why := holdPrefix + " since " + hv.MaintenanceHoldAt.UTC().Format(time.RFC3339)
	if hv.MaintenanceHoldReason != "" {
		why += ": " + hv.MaintenanceHoldReason
	}
	return why
}

// allHeld reports whether a run had nodes and skipped every one for a hold.
func allHeld(nodes []tenant.MaintenanceRunNode) bool {
	for _, n := range nodes {
		if n.Status != tenant.MaintenanceNodeSkipped || !strings.HasPrefix(n.Reason, holdPrefix) {
			return false
		}
	}
	return len(nodes) > 0
}

// nothingUpgraded says why a run touched no host, naming the first skip, which
// is usually the reason for all of them.
func nothingUpgraded(nodes []tenant.MaintenanceRunNode) string {
	why := fmt.Sprintf("no hypervisor was upgraded: all %d were skipped", len(nodes))
	for _, n := range nodes {
		if n.Status == tenant.MaintenanceNodeSkipped && n.Reason != "" {
			return why + "; " + n.Name + ": " + n.Reason
		}
	}
	return why
}

// startNode decides whether a node may have its turn and, if so, cordons it and
// queues its upgrade. It reports whether an upgrade was queued; a node that was
// skipped or failed is saved with its reason.
func (d *runDriver) startNode(ctx context.Context, n *tenant.MaintenanceRunNode) (bool, error) {
	skip := func(reason string) (bool, error) {
		n.Status, n.Reason, n.FinishedAt = tenant.MaintenanceNodeSkipped, reason, &d.now
		return false, d.saveNode(n)
	}

	var hv tenant.Hypervisor
	if err := d.tx.First(&hv, "id = ?", n.HypervisorID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return skip("the machine record no longer exists")
		}
		return false, err
	}
	// THE HOLD COMES FIRST. It is an operator's standing decision about this
	// machine, so it is the reason worth reading even when the agent happens to
	// be offline as well. Checked at the node's turn, not when the run started,
	// so a hold placed mid-run still keeps a node that has not begun.
	if reason := holdReason(hv); reason != "" {
		return skip(reason)
	}
	if reason := d.ineligible(ctx, hv); reason != "" {
		return skip(reason)
	}
	// TWO STRIKES AND IT WAITS FOR A PERSON. A node that has failed its upgrade in
	// consecutive runs will most likely fail it again, and each try is another
	// reboot. Skipped, not failed: it does not stop the run or spend its budget,
	// and the reason is on the node every run so it never goes quiet.
	strikes, err := repo.LoadMaintenanceStrikes(ctx, d.tx, hv.ID)
	if err != nil {
		return false, err
	}
	if s := strikes[hv.ID]; s.Flagged() {
		return skip(fmt.Sprintf("it failed its upgrade in %d maintenance runs in a row, most "+
			"recently: %s. An admin must acknowledge it before maintenance tries it again",
			s.Count, s.LatestReason))
	}

	spec := d.upgradeSpec()

	// Cordon, gate and queue in one SAVEPOINT, so a refusal or a busy agent
	// leaves the machine exactly as it was found.
	var queued *tenant.FleetTask
	var refusals []tenant.DepartureRefusal
	var step, drainRefusal string
	cordonedAt := n.CordonedAt
	err = d.tx.Transaction(func(tx *gorm.DB) error {
		if hv.Schedulable {
			if err := tx.Model(&tenant.Hypervisor{}).Where("id = ?", hv.ID).
				Update("schedulable", false).Error; err != nil {
				return err
			}
			cordonedAt = &d.now
		} else {
			// Already cordoned. Ours to restore only if a failed run before this
			// one cordoned it and never handed it back — the retry inherits that
			// obligation. Anybody else's cordon is left alone.
			//
			// Only this machine's LATEST turn counts. An older failure followed by
			// a success that handed the cordon back has nothing left to inherit.
			var prev tenant.MaintenanceRunNode
			err := tx.Where("hypervisor_id = ? AND run_id <> ? AND started_at IS NOT NULL",
				hv.ID, d.run.ID).Order("started_at DESC").Limit(1).Find(&prev).Error
			if err != nil {
				return err
			}
			if prev.ID != uuid.Nil && prev.Status == tenant.MaintenanceNodeFailed &&
				prev.CordonedAt != nil && !prev.Restored {
				cordonedAt = prev.CordonedAt
			}
		}

		// AGENT FIRST. An outdated agent is brought to this control plane's
		// build before it is trusted with the OS upgrade, so every turn runs
		// today's agent — its fixes included — rather than whatever the host
		// was last given by hand.
		var bee tenant.Bee
		if err := tx.First(&bee, "id = ?", *hv.BeeID).Error; err != nil {
			return err
		}
		if d.agentOutdated(bee) {
			task := agentUpgradeTask(bee.ID, d.cfg.AgentVersion)
			if err := repo.NewFleetRepoGorm(tx).CreateTask(ctx, &task); err != nil {
				return err
			}
			queued, step = &task, tenant.MaintenanceStepAgent
			return nil
		}
		drain, why, derr := d.queueDrainOut(ctx, tx, hv)
		if derr != nil {
			return derr
		}
		if why != "" {
			drainRefusal = why
			return errRolledBack
		}
		if drain != nil {
			queued, step = drain, tenant.MaintenanceStepDrain
			return nil
		}
		task, r, gerr := d.queueDistUpgrade(ctx, tx, *hv.BeeID, spec)
		if gerr != nil {
			return gerr
		}
		if len(r) > 0 {
			refusals = r
			return errRolledBack
		}
		queued, step = task, tenant.MaintenanceStepUpgrade
		return nil
	})
	switch {
	case errors.Is(err, errRolledBack):
		n.Status, n.FinishedAt = tenant.MaintenanceNodeFailed, &d.now
		n.Reason = "the upgrade gate refused: " + refusalText(refusals)
		if drainRefusal != "" {
			// Not upgraded with its guests on it: the window asked for them to be
			// moved first, and there is nowhere to move them.
			n.Reason = "its guests could not be moved off first: " + drainRefusal
		}
		return false, d.saveNode(n)
	case errors.Is(err, repo.ErrBeeBusy):
		return skip("its agent is busy with another task")
	case err != nil:
		return false, err
	}

	deadline := d.now.Add(d.cfg.NodeDeadline)
	n.Status, n.Reason = tenant.MaintenanceNodeUpgrading, ""
	n.TaskID, n.StartedAt, n.Deadline, n.CordonedAt = &queued.ID, &d.now, &deadline, cordonedAt
	n.Step = step
	if err := d.saveNode(n); err != nil {
		return false, err
	}
	runID, hvID, hiveID := d.run.ID, hv.ID, d.run.HiveID
	wasSchedulable := hv.Schedulable
	d.audits = append(d.audits, func(ctx context.Context) {
		if wasSchedulable {
			recordSystemAudit(ctx, d.db, runID, tenant.AuditHypervisorCordon, nil,
				map[string]any{"run_id": runID.String(), "hypervisor_id": hvID.String(),
					"schedulable": false})
		}
		recordSystemAudit(ctx, d.db, runID, tenant.AuditMaintenanceNode, hiveID,
			map[string]any{"run_id": runID.String(), "hypervisor_id": hvID.String(),
				"task_id": queued.ID.String()})
	})
	return true, nil
}

var errRolledBack = errors.New("rolled back")

// upgradeSpec is the dist-upgrade task's spec for this run.
func (d *runDriver) upgradeSpec() []byte {
	spec, _ := json.Marshal(map[string]any{
		// The schedule is the grant. See the package comment in
		// tenant/maintenance.go: this is the ONE condition of the gate lifted.
		"allow_guest_downtime":  true,
		"reboot":                d.run.Reboot,
		"expected_down_seconds": int(d.cfg.ExpectedDown / time.Second),
	})
	return spec
}

// queueDistUpgrade runs the upgrade gate and, if it passes, queues the
// dist-upgrade. Refusals come back unqueued; the caller decides what they mean.
func (d *runDriver) queueDistUpgrade(ctx context.Context, tx *gorm.DB, beeID uuid.UUID,
	spec []byte) (*tenant.FleetTask, []tenant.DepartureRefusal, error) {
	refusals, err := repo.CheckUpgradeForBee(ctx, tx, beeID, spec, d.cfg.ObservationMaxAge, d.now)
	if err != nil || len(refusals) > 0 {
		return nil, refusals, err
	}
	task := tenant.FleetTask{
		BeeID: beeID, Kind: repo.KindDistUpgrade, Spec: datatypes.JSON(spec),
		Status: tenant.FleetTaskPending,
	}
	if err := repo.NewFleetRepoGorm(tx).CreateTask(ctx, &task); err != nil {
		return nil, nil, err
	}
	return &task, nil, nil
}

// agentOutdated reports whether a bee runs something other than the build this
// control plane ships — the same test the agent-upgrade endpoint applies: the
// digest when the agent reports one, the version when it is too old to.
func (d *runDriver) agentOutdated(b tenant.Bee) bool {
	if len(d.cfg.AgentDigests) == 0 {
		return false
	}
	if b.AgentDigest != "" {
		return !d.cfg.AgentDigests[b.AgentDigest]
	}
	return b.AgentVersion != d.cfg.AgentVersion
}

func agentUpgradeTask(beeID uuid.UUID, version string) tenant.FleetTask {
	spec, _ := json.Marshal(map[string]string{"version": version})
	return tenant.FleetTask{
		BeeID: beeID, Kind: repo.KindAgentUpgrade, Spec: datatypes.JSON(spec),
		Status: tenant.FleetTaskPending,
	}
}

// refusalText renders gate refusals with their detail: "would cost quorum" is
// not actionable until it says which members are already down.
func refusalText(refusals []tenant.DepartureRefusal) string {
	parts := make([]string, 0, len(refusals))
	for _, r := range refusals {
		if r.Detail != "" {
			parts = append(parts, r.Summary+" ("+r.Detail+")")
		} else {
			parts = append(parts, r.Summary)
		}
	}
	return strings.Join(parts, "; ")
}

// ineligible says why a node may not take its turn, or "" when it may.
//
// DETACHED MACHINES ARE SKIPPED, NOT FAILED. A machine with no agent, an
// offline agent, or one part-way through leaving cannot be handed an upgrade,
// and failing the run over it would block every other node's maintenance for as
// long as that one machine stays broken. The reason is on the node, every run,
// so it never goes quiet.
func (d *runDriver) ineligible(_ context.Context, hv tenant.Hypervisor) string {
	if d.hive != nil {
		if hv.HiveID == nil || *hv.HiveID != d.hive.ID {
			return "it has left this cluster since the run started"
		}
	} else if hv.HiveID != nil {
		return "it has joined a cluster since the run started"
	}
	if hv.DepartingAt != nil {
		return "a departure from its cluster is under way"
	}
	if hv.BeeID == nil {
		return "no agent is attached to this machine"
	}
	var bee tenant.Bee
	if err := d.tx.First(&bee, "id = ?", *hv.BeeID).Error; err != nil {
		return "no agent is attached to this machine"
	}
	switch bee.LivenessAt(d.now, d.cfg.OnlineGrace) {
	case tenant.BeeStatusOnline:
	case tenant.BeeStatusUnavailable:
		return "its agent has declared itself unavailable: " + bee.UnavailableReason
	default:
		if bee.LastSeenAt == nil {
			return "its agent has never reported"
		}
		return "its agent has been offline since " + bee.LastSeenAt.UTC().Format(time.RFC3339)
	}
	if d.hive != nil && !strings.EqualFold(bee.ObservedCluster, d.hive.Name) {
		return "its agent does not report being in this cluster"
	}
	return ""
}

// checkInFlight decides whether the node in flight has finished. It reports
// done once the node has succeeded or failed.
//
// "BACK" IS NOT "THE TASK SUCCEEDED". The task succeeding means the agent ran
// its post-reboot verification; the node is back when its agent is also
// heartbeating with no declared absence and — in a cluster — reports the
// cluster quorate. Only then does the next node go, because the next node's
// reboot is safe only if this one is counting again.
func (d *runDriver) checkInFlight(ctx context.Context, n *tenant.MaintenanceRunNode) (bool, error) {
	fail := func(reason string) (bool, error) {
		n.Status, n.Reason, n.FinishedAt = tenant.MaintenanceNodeFailed, reason, &d.now
		// Left cordoned on purpose: a node that did not come back must not take
		// placements until somebody has looked at it.
		return true, d.saveNode(n)
	}
	late := n.Deadline != nil && d.now.After(*n.Deadline)

	var task tenant.FleetTask
	if n.TaskID == nil {
		return fail("its upgrade task was never recorded")
	}
	if err := d.tx.First(&task, "id = ?", *n.TaskID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return fail("its upgrade task no longer exists")
		}
		return false, err
	}

	if n.Step == tenant.MaintenanceStepReturn {
		var hv tenant.Hypervisor
		if err := d.tx.First(&hv, "id = ?", n.HypervisorID).Error; err != nil {
			return false, err
		}
		return d.checkReturn(ctx, n, task, late, hv)
	}

	switch task.Status {
	case tenant.FleetTaskFailed, tenant.FleetTaskCancelled:
		why := task.Error
		if why == "" {
			why = "the task was " + task.Status
		}
		if n.Step == tenant.MaintenanceStepDrain {
			// Out moves plan before moving, so a refusal moved nothing; a failure
			// part-way leaves the guests it did move on their targets, recorded
			// here, and the rest where they were. Either way the node is not
			// upgraded, and it stays cordoned for a person.
			moved := migrationsFrom(task.Result, "out")
			n.Migrations = append(n.Migrations, moved...)
			if detail := drainRefusalText(moved); detail != "" {
				why = detail
			}
			// A drain that stopped part-way leaves the guests it did move running
			// on their targets. They are fine where they are, but not home, and
			// the reason has to say so: nothing brings them back automatically
			// once the node's turn has failed.
			if away := movedAway(moved); away != "" {
				why += "; already moved and still running elsewhere: " + away
			}
			return fail("its guests could not be moved off first: " + why)
		}
		if n.Step == tenant.MaintenanceStepAgent {
			// Nothing was upgraded and nothing rebooted; the host is as it was,
			// cordoned by this run. Failing here keeps an OS upgrade off a host
			// whose agent could not even replace itself.
			return fail("its agent could not be upgraded first: " + why)
		}
		return fail("the upgrade failed: " + why)
	case tenant.FleetTaskSucceeded:
	default:
		if !late {
			return false, nil
		}
		// An agent that never collected its task. Withdrawn so it cannot pick up
		// a reboot hours later, when it returns in the middle of something else.
		// One already claimed is left — it may be mid-reboot.
		if task.Status == tenant.FleetTaskPending {
			if err := d.tx.Model(&tenant.FleetTask{}).
				Where("id = ? AND status = ?", task.ID, tenant.FleetTaskPending).
				Updates(map[string]any{"status": tenant.FleetTaskCancelled, "finished_at": d.now,
					"error": "withdrawn: the maintenance window's deadline for this node passed"}).
				Error; err != nil {
				return false, err
			}
		}
		return fail(fmt.Sprintf("its upgrade did not finish within %s (the task is %s)",
			d.cfg.NodeDeadline, task.Status))
	}

	var hv tenant.Hypervisor
	var bee tenant.Bee
	if err := d.tx.First(&hv, "id = ?", n.HypervisorID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return fail("the machine record disappeared during its upgrade")
		}
		return false, err
	}
	if hv.BeeID == nil || d.tx.First(&bee, "id = ?", *hv.BeeID).Error != nil {
		return fail("its agent was detached during its upgrade")
	}
	if n.Step == tenant.MaintenanceStepAgent {
		return d.afterAgentUpgrade(ctx, n, hv, bee, late, fail)
	}
	if n.Step == tenant.MaintenanceStepDrain {
		n.Migrations = append(n.Migrations, migrationsFrom(task.Result, "out")...)
		return d.advanceToUpgrade(ctx, n, bee, late, fail)
	}
	// The quorum report must be from AFTER the upgrade finished. The flag a node
	// sent before it went down for its reboot is still on the row, still true,
	// and says nothing about whether it is voting now. The task finishing is the
	// agent's post-reboot verification, so a report at or after it is from the
	// host that came back.
	since := task.FinishedAt
	if since == nil {
		since = n.StartedAt
	}
	notBack := ""
	switch {
	case bee.LivenessAt(d.now, d.cfg.OnlineGrace) != tenant.BeeStatusOnline:
		notBack = "its agent is not heartbeating"
	case d.hive != nil && (bee.ObservedMembershipAt == nil || since == nil ||
		bee.ObservedMembershipAt.Before(*since)):
		notBack = "it has not reported its cluster membership since the upgrade"
	case d.hive != nil && !bee.ObservedQuorate:
		notBack = "it does not report the cluster quorate"
	}
	if notBack != "" {
		if !late {
			return false, nil
		}
		return fail(fmt.Sprintf("it upgraded but was not back within %s: %s",
			d.cfg.NodeDeadline, notBack))
	}

	// RETURN HOME before calling it done: the guests moved out for this turn go
	// back to the node now that it is upgraded and verified.
	if d.run.DrainMode == tenant.DrainReturnHome && len(pendingReturns(n)) > 0 {
		return d.startOrContinueReturn(ctx, n, hv)
	}
	n.Status, n.FinishedAt = tenant.MaintenanceNodeSucceeded, &d.now
	if err := d.restoreCordon(n, hv); err != nil {
		return false, err
	}
	return true, d.saveNode(n)
}

// afterAgentUpgrade moves a node from its agent step to the OS upgrade.
//
// The agent task succeeding means the new binary is installed; it restarts
// afterwards, declaring itself unavailable while it does. So the upgrade waits
// until the agent is online again AND reports the build it was given — an
// agent that came back on its old binary (a rolled-back self-upgrade) must not
// be handed the OS upgrade as if it were current.
func (d *runDriver) afterAgentUpgrade(ctx context.Context, n *tenant.MaintenanceRunNode,
	hv tenant.Hypervisor, bee tenant.Bee, late bool, fail func(string) (bool, error)) (bool, error) {
	if bee.LivenessAt(d.now, d.cfg.OnlineGrace) != tenant.BeeStatusOnline || d.agentOutdated(bee) {
		if !late {
			return false, nil
		}
		why := "it is not back online"
		if d.agentOutdated(bee) {
			why = "it still reports " + agentLabel(bee) + ", not " + d.cfg.AgentVersion
		}
		return fail(fmt.Sprintf("its agent was upgraded but did not come back on the new build "+
			"within %s: %s", d.cfg.NodeDeadline, why))
	}
	// The agent is current: drain next if the window drains, otherwise straight
	// on to the upgrade.
	var drain *tenant.FleetTask
	var drainWhy string
	if err := d.tx.Transaction(func(tx *gorm.DB) error {
		var err error
		drain, drainWhy, err = d.queueDrainOut(ctx, tx, hv)
		return err
	}); err != nil {
		if errors.Is(err, repo.ErrBeeBusy) && !late {
			return false, nil
		}
		return false, err
	}
	if drainWhy != "" {
		return fail("its guests could not be moved off first: " + drainWhy)
	}
	if drain != nil {
		deadline := d.now.Add(d.cfg.NodeDeadline)
		n.Step, n.TaskID, n.Deadline = tenant.MaintenanceStepDrain, &drain.ID, &deadline
		return false, d.saveNode(n)
	}
	return d.advanceToUpgrade(ctx, n, bee, late, fail)
}

// advanceToUpgrade runs the upgrade gate again and queues the dist-upgrade:
// after the agent step, or after the drain.
func (d *runDriver) advanceToUpgrade(ctx context.Context, n *tenant.MaintenanceRunNode,
	bee tenant.Bee, late bool, fail func(string) (bool, error)) (bool, error) {
	var queued *tenant.FleetTask
	var refusals []tenant.DepartureRefusal
	err := d.tx.Transaction(func(tx *gorm.DB) error {
		task, r, err := d.queueDistUpgrade(ctx, tx, bee.ID, d.upgradeSpec())
		if err != nil {
			return err
		}
		if len(r) > 0 {
			refusals = r
			return errRolledBack
		}
		queued = task
		return nil
	})
	switch {
	case errors.Is(err, errRolledBack):
		// The gate is asked again, not carried over from the start of the turn:
		// the agent step took time, and the cluster may have changed under it.
		return fail("the upgrade gate refused: " + refusalText(refusals))
	case errors.Is(err, repo.ErrBeeBusy):
		// The agent task is finished but not yet cleared; try again next tick.
		if !late {
			return false, nil
		}
		return fail("its agent stayed busy after its agent upgrade")
	case err != nil:
		return false, err
	}
	// A fresh deadline for the OS upgrade: the agent step's time is not taken
	// out of what an upgrade and a reboot are allowed.
	deadline := d.now.Add(d.cfg.NodeDeadline)
	n.Step, n.TaskID, n.Deadline = tenant.MaintenanceStepUpgrade, &queued.ID, &deadline
	runID, hvID, hiveID := d.run.ID, n.HypervisorID, d.run.HiveID
	d.audits = append(d.audits, func(ctx context.Context) {
		recordSystemAudit(ctx, d.db, runID, tenant.AuditMaintenanceNode, hiveID,
			map[string]any{"run_id": runID.String(), "hypervisor_id": hvID.String(),
				"task_id": queued.ID.String(), "step": tenant.MaintenanceStepUpgrade})
	})
	return false, d.saveNode(n)
}

func agentLabel(b tenant.Bee) string {
	if b.AgentVersion != "" {
		return b.AgentVersion
	}
	return "an unknown build"
}

// restoreCordon hands the cordon back, when it was this run's to hand back.
//
// A node cordoned BY HAND after the run cordoned it stays cordoned: somebody
// decided something about that machine during the window, and the run cannot
// tell what. Read from the audit trail, which records every cordon and uncordon
// with who did it; the run's own are written as the system and do not count.
func (d *runDriver) restoreCordon(n *tenant.MaintenanceRunNode, hv tenant.Hypervisor) error {
	if n.CordonedAt == nil || n.Restored {
		return nil
	}
	if hv.Schedulable {
		// Somebody already uncordoned it. Nothing to hand back.
		n.Restored = true
		return nil
	}
	// A machine that left this run's scope during its turn — departing, or
	// moved to another cluster or into one — is no longer this run's to hand
	// back. Uncordoning it would offer placements on a host that is leaving, or
	// that another cluster's maintenance now owns.
	if reason := d.leftScope(hv); reason != "" {
		n.Reason = "left cordoned: " + reason + " during maintenance"
		return nil
	}
	var touched int64
	if err := d.tx.Model(&tenant.AuditEvent{}).
		Where("target_kind = ? AND target_id = ? AND action IN ? AND principal_kind <> ? "+
			"AND created_at > ?", tenant.AuditTargetHypervisor, hv.ID,
			[]string{tenant.AuditHypervisorCordon, tenant.AuditHypervisorUncordon},
			tenant.PrincipalKindSystem, *n.CordonedAt).
		Count(&touched).Error; err != nil {
		return err
	}
	if touched > 0 {
		n.Reason = "left cordoned: it was cordoned by hand during maintenance"
		return nil
	}
	if err := d.tx.Model(&tenant.Hypervisor{}).Where("id = ? AND NOT schedulable", hv.ID).
		Update("schedulable", true).Error; err != nil {
		return err
	}
	n.Restored = true
	runID, hvID := d.run.ID, hv.ID
	d.audits = append(d.audits, func(ctx context.Context) {
		recordSystemAudit(ctx, d.db, runID, tenant.AuditHypervisorUncordon, nil,
			map[string]any{"run_id": runID.String(), "hypervisor_id": hvID.String(),
				"schedulable": true})
	})
	return nil
}

// leftScope says how a machine has left the run's scope, or "" if it has not.
func (d *runDriver) leftScope(hv tenant.Hypervisor) string {
	switch {
	case hv.DepartingAt != nil:
		return "a departure from its cluster was requested"
	case d.hive != nil && (hv.HiveID == nil || *hv.HiveID != d.hive.ID):
		return "it left this cluster"
	case d.hive == nil && hv.HiveID != nil:
		return "it joined a cluster"
	}
	return ""
}

// recordSystemAudit writes an action no person took. The principal is the run
// itself, so "which run cordoned this" is one lookup.
func recordSystemAudit(ctx context.Context, db *gorm.DB, runID uuid.UUID, action string,
	hiveID *uuid.UUID, meta map[string]any) {
	recordSystemAuditOutcome(ctx, db, runID, action, hiveID, tenant.AuditOutcomeOK, meta)
}

func recordSystemAuditOutcome(ctx context.Context, db *gorm.DB, runID uuid.UUID, action string,
	hiveID *uuid.UUID, outcome string, meta map[string]any) {
	target, targetID := tenant.AuditTargetFleet, (*uuid.UUID)(nil)
	if hiveID != nil {
		target, targetID = tenant.AuditTargetHive, hiveID
	}
	if hv, ok := meta["hypervisor_id"].(string); ok &&
		(action == tenant.AuditHypervisorCordon || action == tenant.AuditHypervisorUncordon) {
		if id, err := uuid.Parse(hv); err == nil {
			target, targetID = tenant.AuditTargetHypervisor, &id
		}
	}
	ev := &tenant.AuditEvent{
		PrincipalID: runID, PrincipalKind: tenant.PrincipalKindSystem,
		Action: action, TargetKind: target, TargetID: targetID,
		Outcome: outcome, Metadata: repo.AuditMetadata(meta),
	}
	if err := repo.RecordAudit(ctx, db.Session(&gorm.Session{NewDB: true}), ev); err != nil {
		slog.ErrorContext(ctx, "a maintenance action was NOT written to the audit trail",
			"action", action, "run_id", runID, "error", err)
	}
}

func scopeWhere(q *gorm.DB, hiveID *uuid.UUID) *gorm.DB {
	if hiveID == nil {
		return q.Where("hive_id IS NULL AND standalone")
	}
	return q.Where("hive_id = ?", *hiveID)
}

func maintenanceScopeKey(hiveID *uuid.UUID) string {
	if hiveID == nil {
		return "maintenance:standalone"
	}
	return "maintenance:" + hiveID.String()
}

func hypervisorLabel(hv tenant.Hypervisor) string {
	if hv.Name != nil && *hv.Name != "" {
		return *hv.Name
	}
	if hv.Address != "" {
		return hv.Address
	}
	return hv.ID.String()
}
