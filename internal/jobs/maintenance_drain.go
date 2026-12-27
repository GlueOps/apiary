package jobs

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"sort"
	"strings"

	"github.com/google/uuid"
	"gorm.io/datatypes"
	"gorm.io/gorm"

	"github.com/glueops/apiary/internal/models/tenant"
	"github.com/glueops/apiary/internal/repo"
)

// MAINTENANCE DRAIN — moving a node's guests away before it is upgraded.
//
// The agent does the moving (task fleet.host.migrate-guests, run on the host
// that holds the guests); this file decides WHERE and records WHAT MOVED. The
// contract with the agent:
//
//	spec   {"mode":"out"|"return", "targets":[node...], "moves":[{"vmid","to"}],
//	        "bwlimit_mib":N, "migration_network":"cidr"}
//	result {"moves":[{"vmid","name","type","from","to","status","reason"}]}
//	        status: moved | failed | refused | absent
//
// mode=out plans every guest before moving any and refuses the lot if one cannot
// be moved or placed, so a refusal leaves the node exactly as it was. mode=return
// carries on past a failed move: a guest that cannot go home stays where it is,
// running, and is reported.

type migrateMove struct {
	VMID string `json:"vmid"`
	To   string `json:"to"`
}

type migrateSpec struct {
	Mode             string        `json:"mode"`
	Targets          []string      `json:"targets,omitempty"`
	Moves            []migrateMove `json:"moves,omitempty"`
	BwlimitMiB       int           `json:"bwlimit_mib,omitempty"`
	MigrationNetwork string        `json:"migration_network,omitempty"`
}

type migrateResult struct {
	Moves []tenant.MaintenanceMigration `json:"moves"`
}

// migrationsFrom reads an agent's result, tagging each move with its direction.
func migrationsFrom(raw datatypes.JSON, direction string) []tenant.MaintenanceMigration {
	if len(raw) == 0 {
		return nil
	}
	var r migrateResult
	if err := json.Unmarshal(raw, &r); err != nil {
		return nil
	}
	for i := range r.Moves {
		r.Moves[i].Direction = direction
	}
	return r.Moves
}

func (d *runDriver) draining() bool { return d.run.DrainMode != tenant.DrainOff }

// drainTargets names the nodes this node's guests may move to, or says why
// there are none.
//
// In this cluster, not this node, with an agent and a name, not cordoned (a
// cordon withdraws a node from new placements, and a guest arriving is one) and
// not departing, not on maintenance hold (a held host is dedicated, and other
// nodes' guests landing on it would undo that); within the window's target list
// when it has one. One-way only
// moves guests onto nodes this run has already upgraded, so nothing lands on a
// host that is still waiting for its own reboot.
func (d *runDriver) drainTargets(tx *gorm.DB, hv tenant.Hypervisor) ([]string, string, error) {
	if d.run.HiveID == nil {
		return nil, "a node in no cluster has nowhere to move its guests", nil
	}
	var hvs []tenant.Hypervisor
	if err := tx.Where("hive_id = ? AND id <> ? AND name IS NOT NULL AND bee_id IS NOT NULL "+
		"AND schedulable AND departing_at IS NULL AND maintenance_hold_at IS NULL", *d.run.HiveID, hv.ID).Find(&hvs).Error; err != nil {
		return nil, "", err
	}
	allowed := map[uuid.UUID]bool{}
	for _, id := range d.run.DrainTargets {
		allowed[id] = true
	}
	upgraded := map[uuid.UUID]bool{}
	if d.run.DrainMode == tenant.DrainOneWay {
		var ids []uuid.UUID
		if err := tx.Model(&tenant.MaintenanceRunNode{}).
			Where("run_id = ? AND status = ?", d.run.ID, tenant.MaintenanceNodeSucceeded).
			Pluck("hypervisor_id", &ids).Error; err != nil {
			return nil, "", err
		}
		for _, id := range ids {
			upgraded[id] = true
		}
	}
	var names []string
	for _, t := range hvs {
		if len(allowed) > 0 && !allowed[t.ID] {
			continue
		}
		if d.run.DrainMode == tenant.DrainOneWay && !upgraded[t.ID] {
			continue
		}
		names = append(names, *t.Name)
	}
	sort.Strings(names)
	if len(names) == 0 {
		switch {
		case d.run.DrainMode == tenant.DrainOneWay:
			return nil, "one-way moves guests only onto nodes already upgraded in this run, and " +
				"none of the allowed targets is yet; a one-way run needs an empty node to start from", nil
		case len(allowed) > 0:
			return nil, "none of the window's drain targets is available (each must be in this " +
				"cluster, uncordoned, not departing, not on maintenance hold, with an agent)", nil
		default:
			return nil, "no other node in this cluster can take guests (uncordoned, not departing, " +
				"not on maintenance hold, with an agent)", nil
		}
	}
	return names, "", nil
}

// queueDrainOut decides whether this node's turn drains first and, if so,
// queues the migration. A non-empty refusal means the node cannot be drained
// and must not be upgraded with its guests on it.
func (d *runDriver) queueDrainOut(ctx context.Context, tx *gorm.DB, hv tenant.Hypervisor) (
	task *tenant.FleetTask, refusal string, err error) {
	if !d.draining() {
		return nil, "", nil
	}
	targets, why, err := d.drainTargets(tx, hv)
	if err != nil {
		return nil, "", err
	}
	if why != "" {
		// A node the last capacity sync saw empty has nothing to move, so having
		// nowhere to move it is no reason to stop. One with guests is.
		if hv.ObservedGuests == 0 {
			return nil, "", nil
		}
		return nil, why, nil
	}
	spec, _ := json.Marshal(migrateSpec{Mode: "out", Targets: targets,
		BwlimitMiB: d.run.DrainBwlimitMiB, MigrationNetwork: d.run.MigrationNetwork})
	t := tenant.FleetTask{BeeID: *hv.BeeID, Kind: repo.KindMigrateGuests,
		Spec: datatypes.JSON(spec), Status: tenant.FleetTaskPending}
	if err := repo.NewFleetRepoGorm(tx).CreateTask(ctx, &t); err != nil {
		return nil, "", err
	}
	return &t, "", nil
}

// pendingReturns are guests moved out for this node that have no move back yet.
func pendingReturns(n *tenant.MaintenanceRunNode) []tenant.MaintenanceMigration {
	back := map[string]bool{}
	for _, m := range n.Migrations {
		if m.Direction == "back" {
			back[m.VMID] = true
		}
	}
	var out []tenant.MaintenanceMigration
	for _, m := range n.Migrations {
		if m.Direction == "out" && m.Status == "moved" && !back[m.VMID] {
			out = append(out, m)
		}
	}
	return out
}

// startOrContinueReturn queues the next host's move back, or finishes the node
// when every guest has been dealt with. It never fails the node: the upgrade is
// done and verified, and a guest that cannot go home is running elsewhere —
// "leave it, flag it".
func (d *runDriver) startOrContinueReturn(ctx context.Context, n *tenant.MaintenanceRunNode,
	hv tenant.Hypervisor) (bool, error) {
	pending := pendingReturns(n)
	if len(pending) == 0 {
		return d.finishReturn(n, hv)
	}
	// One host at a time: a bee holds one task, and each holding host moves its
	// own guests. The first host in name order goes next.
	byHost := map[string][]tenant.MaintenanceMigration{}
	for _, m := range pending {
		byHost[m.To] = append(byHost[m.To], m)
	}
	hosts := make([]string, 0, len(byHost))
	for h := range byHost {
		hosts = append(hosts, h)
	}
	sort.Strings(hosts)
	host := hosts[0]
	group := byHost[host]

	var holder tenant.Hypervisor
	err := d.tx.Where("name = ? AND hive_id = ? AND bee_id IS NOT NULL", host, d.run.HiveID).
		First(&holder).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		d.recordBack(n, group, "failed", "the node holding it is no longer known to this cluster")
		return d.startOrContinueReturn(ctx, n, hv)
	}
	if err != nil {
		return false, err
	}
	moves := make([]migrateMove, 0, len(group))
	for _, m := range group {
		moves = append(moves, migrateMove{VMID: m.VMID, To: *hv.Name})
	}
	spec, _ := json.Marshal(migrateSpec{Mode: "return", Moves: moves,
		BwlimitMiB: d.run.DrainBwlimitMiB, MigrationNetwork: d.run.MigrationNetwork})
	t := tenant.FleetTask{BeeID: *holder.BeeID, Kind: repo.KindMigrateGuests,
		Spec: datatypes.JSON(spec), Status: tenant.FleetTaskPending}
	if err := repo.NewFleetRepoGorm(d.tx).CreateTask(ctx, &t); err != nil {
		if errors.Is(err, repo.ErrBeeBusy) {
			// The holder is busy with something else; try again next tick. The
			// step stays return so the node is not reported done meanwhile.
			n.Step = tenant.MaintenanceStepReturn
			return false, d.saveNode(n)
		}
		return false, err
	}
	deadline := d.now.Add(d.cfg.NodeDeadline)
	n.Step, n.TaskID, n.Deadline = tenant.MaintenanceStepReturn, &t.ID, &deadline
	return false, d.saveNode(n)
}

// checkReturn follows a move-back task run on the host holding the guests.
func (d *runDriver) checkReturn(ctx context.Context, n *tenant.MaintenanceRunNode,
	task tenant.FleetTask, late bool, hv tenant.Hypervisor) (bool, error) {
	var spec migrateSpec
	_ = json.Unmarshal(task.Spec, &spec)
	group := map[string]bool{}
	for _, m := range spec.Moves {
		group[m.VMID] = true
	}
	switch task.Status {
	case tenant.FleetTaskSucceeded, tenant.FleetTaskFailed, tenant.FleetTaskCancelled:
		reported := migrationsFrom(task.Result, "back")
		n.Migrations = append(n.Migrations, reported...)
		why := "the move back reported nothing for it"
		if task.Status != tenant.FleetTaskSucceeded {
			why = "the move back did not run: " + strings.TrimSpace(task.Error)
		}
		d.recordBack(n, d.unreported(n, group), "failed", why)
	default:
		if !late {
			return false, nil
		}
		d.recordBack(n, d.unreported(n, group), "failed",
			fmt.Sprintf("the move back did not finish within %s", d.cfg.NodeDeadline))
	}
	return d.startOrContinueReturn(ctx, n, hv)
}

// unreported are the moved-out guests in group that have no move back recorded.
func (d *runDriver) unreported(n *tenant.MaintenanceRunNode, group map[string]bool) []tenant.MaintenanceMigration {
	var out []tenant.MaintenanceMigration
	for _, m := range pendingReturns(n) {
		if group[m.VMID] {
			out = append(out, m)
		}
	}
	return out
}

func (d *runDriver) recordBack(n *tenant.MaintenanceRunNode, ms []tenant.MaintenanceMigration,
	status, reason string) {
	for _, m := range ms {
		n.Migrations = append(n.Migrations, tenant.MaintenanceMigration{
			VMID: m.VMID, Name: m.Name, Type: m.Type, From: m.To, To: m.From,
			Direction: "back", Status: status, Reason: reason,
		})
	}
}

// finishReturn ends the node's turn: succeeded, with any guest left away named
// in its reason so the run says what still needs a person.
func (d *runDriver) finishReturn(n *tenant.MaintenanceRunNode, hv tenant.Hypervisor) (bool, error) {
	// The move back may not carry the guest's name; the move out did.
	names := map[string]string{}
	for _, m := range n.Migrations {
		if m.Direction == "out" && m.Name != "" {
			names[m.VMID] = m.Name
		}
	}
	var away []string
	for _, m := range n.Migrations {
		if m.Direction == "back" && m.Status != "moved" && m.Status != "absent" {
			if m.Name == "" {
				m.Name = names[m.VMID]
			}
			away = append(away, fmt.Sprintf("%s on %s (%s)", label(m), m.From, m.Reason))
		}
	}
	n.Status, n.FinishedAt = tenant.MaintenanceNodeSucceeded, &d.now
	if len(away) > 0 {
		n.Reason = fmt.Sprintf("upgraded, but %d guest(s) were not moved back and are still "+
			"running elsewhere: %s", len(away), strings.Join(away, "; "))
	}
	if err := d.restoreCordon(n, hv); err != nil {
		return false, err
	}
	return true, d.saveNode(n)
}

func label(m tenant.MaintenanceMigration) string {
	if m.Name != "" {
		return m.Name + " (" + m.VMID + ")"
	}
	return m.VMID
}

// drainRefusalText summarises the guests an out move refused, for the node's
// failure reason.
func drainRefusalText(ms []tenant.MaintenanceMigration) string {
	var parts []string
	for _, m := range ms {
		if m.Status == "refused" || m.Status == "failed" {
			parts = append(parts, label(m)+": "+m.Reason)
		}
	}
	return strings.Join(parts, "; ")
}

// movedAway lists the guests an out move did move, as "name (vmid) on target".
func movedAway(ms []tenant.MaintenanceMigration) string {
	var parts []string
	for _, m := range ms {
		if m.Status == "moved" {
			parts = append(parts, label(m)+" on "+m.To)
		}
	}
	return strings.Join(parts, ", ")
}
