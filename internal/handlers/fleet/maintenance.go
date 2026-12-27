package fleet

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/google/uuid"
	"gorm.io/gorm"

	"gorm.io/gorm/clause"

	"github.com/glueops/apiary/internal/apimiddleware"
	"github.com/glueops/apiary/internal/models/tenant"
	"github.com/glueops/apiary/internal/repo"
)

// MaintenanceScheduleInput is the editable part of a schedule.
type MaintenanceScheduleInput struct {
	Name string `json:"name" maxLength:"100"`
	Kind string `json:"kind" enum:"recurring,once"`
	// Recurring only.
	Weekdays  []int  `json:"weekdays,omitempty" doc:"Days the window opens on, 0 = Sunday … 6 = Saturday, in timezone."`
	StartTime string `json:"start_time,omitempty" doc:"Local time the window opens, HH:MM 24-hour, in timezone." example:"02:00"`
	Timezone  string `json:"timezone,omitempty" doc:"IANA zone name. Required for a recurring window: 02:00 means 02:00 local in summer and in winter." example:"Europe/Helsinki"`
	// Once only.
	OnceAt *time.Time `json:"once_at,omitempty" doc:"When a one-off window opens. A time in the past still opens the window now, provided the window has not already closed."`

	DurationMinutes int    `json:"duration_minutes" minimum:"15" maximum:"720" doc:"How long the window stays open. A node already rebooting when it closes is allowed to finish; no new node starts."`
	Reboot          string `json:"reboot" enum:"if-needed,always,never" doc:"Reboot policy each node's dist-upgrade runs with."`
	Enabled         bool   `json:"enabled"`

	MaxNodesPerRun int      `json:"max_nodes_per_run,omitempty" minimum:"0" maximum:"1000" doc:"The most nodes one run works; 0 (the default) is all of them. The rest are left for the next window, which starts with the least recently maintained."`
	MaintenancePct int      `json:"maintenance_pct,omitempty" minimum:"0" maximum:"50" doc:"Failure budget, as a percentage of the run's size: the run carries on past failed nodes, one at a time, until failures exceed it. 0 (the default) stops at the first failure. In a cluster, a run carries on past a failure only while the cluster keeps a vote to spare."`
	DrainMode      string   `json:"drain_mode,omitempty" enum:"off,return-home,one-way" doc:"Move each node's guests off before upgrading it. off (the default): guests go down with the reboot. return-home: guests are live-migrated to other nodes and moved back once the node is upgraded. one-way: nodes are taken emptiest first and guests move only onto nodes this run has already upgraded, where they stay. A node with a guest that cannot be moved or placed fails before anything moves. Clusters only."`
	DrainTargets   []string `json:"drain_targets,omitempty" doc:"Hypervisor ids in this window's cluster that guests may move to. Empty means any other node in the cluster."`
	DrainBwlimit   int      `json:"drain_bwlimit_mib,omitempty" minimum:"0" maximum:"100000" doc:"Per-migration bandwidth limit in MiB/s; 0 is no limit."`
	MigrationNet   string   `json:"migration_network,omitempty" maxLength:"64" doc:"CIDR for migration traffic, e.g. the cluster's private network; empty uses the cluster default."`
}

// CreateMaintenanceScheduleRequest names the scope as well as the window.
type CreateMaintenanceScheduleRequest struct {
	Body struct {
		MaintenanceScheduleInput
		// EXACTLY ONE of these. A schedule with neither is refused rather than read
		// as standalone: that default would reboot every unclustered machine in
		// the organization on behalf of somebody who forgot a field.
		HiveID     string `json:"hive_id,omitempty" format:"uuid" doc:"The cluster this window maintains."`
		Standalone bool   `json:"standalone,omitempty" doc:"True maintains the standalone pool instead: every hypervisor in no cluster, resolved when each run starts."`
	}
}

type UpdateMaintenanceScheduleRequest struct {
	ID   string `path:"id" format:"uuid"`
	Body MaintenanceScheduleInput
}

type MaintenanceScheduleIDRequest struct {
	ID string `path:"id" format:"uuid"`
}

// MaintenanceScheduleView is a schedule with its next openings, so a wrong zone
// or weekday is visible before it reboots anything.
type MaintenanceScheduleView struct {
	ID              string   `json:"id" format:"uuid"`
	HiveID          string   `json:"hive_id,omitempty" format:"uuid"`
	HiveName        string   `json:"hive_name,omitempty"`
	Standalone      bool     `json:"standalone"`
	Name            string   `json:"name"`
	Kind            string   `json:"kind" enum:"recurring,once"`
	Weekdays        []int    `json:"weekdays"`
	StartTime       string   `json:"start_time,omitempty"`
	Timezone        string   `json:"timezone,omitempty"`
	OnceAt          string   `json:"once_at,omitempty" format:"date-time"`
	DurationMinutes int      `json:"duration_minutes"`
	Reboot          string   `json:"reboot"`
	Enabled         bool     `json:"enabled"`
	MaxNodesPerRun  int      `json:"max_nodes_per_run" doc:"0 is every node in scope."`
	MaintenancePct  int      `json:"maintenance_pct"`
	DrainMode       string   `json:"drain_mode" enum:"off,return-home,one-way"`
	DrainTargets    []string `json:"drain_targets"`
	DrainBwlimit    int      `json:"drain_bwlimit_mib"`
	MigrationNet    string   `json:"migration_network,omitempty"`
	OpenNow         bool     `json:"open_now" doc:"The window is open at this moment."`
	NextOpenings    []string `json:"next_openings" doc:"The next three times the window opens, UTC."`
	LastWindowAt    string   `json:"last_window_at,omitempty" format:"date-time"`
}

type MaintenanceScheduleResponse struct{ Body MaintenanceScheduleView }

type ListMaintenanceSchedulesResponse struct {
	Body struct {
		Schedules []MaintenanceScheduleView `json:"schedules"`
	}
}

type MaintenanceRunNodeView struct {
	HypervisorID string                     `json:"hypervisor_id" format:"uuid"`
	Name         string                     `json:"name"`
	Status       string                     `json:"status" enum:"pending,upgrading,succeeded,failed,skipped"`
	Reason       string                     `json:"reason,omitempty" doc:"Why it was skipped or failed, or why it was left cordoned."`
	TaskID       string                     `json:"task_id,omitempty" format:"uuid"`
	Migrations   []MaintenanceMigrationView `json:"migrations" doc:"Every guest moved for this node's turn: out before the upgrade, back after it."`
	Step         string                     `json:"step,omitempty" enum:"agent,drain,upgrade,return" doc:"Which part of an upgrading node's turn task_id belongs to: agent (its agent is being brought to the control plane's build first) or upgrade (the dist-upgrade and reboot). Absent on runs from before agents were upgraded first."`
	LeftCordoned bool                       `json:"left_cordoned" doc:"The run cordoned this node and has not handed the cordon back: it failed, or somebody cordoned it by hand meanwhile."`
	StartedAt    string                     `json:"started_at,omitempty" format:"date-time"`
	Deadline     string                     `json:"deadline,omitempty" format:"date-time"`
	FinishedAt   string                     `json:"finished_at,omitempty" format:"date-time"`
}

type MaintenanceRunView struct {
	ID            string                   `json:"id" format:"uuid"`
	ScheduleID    string                   `json:"schedule_id,omitempty" format:"uuid"`
	ScheduleName  string                   `json:"schedule_name,omitempty"`
	Trigger       string                   `json:"trigger,omitempty" enum:"scheduled,one-off" doc:"How the run came about, from its window's kind: scheduled (a recurring window) or one-off (Run now, or a one-off window). Absent when the window has since been deleted."`
	HiveID        string                   `json:"hive_id,omitempty" format:"uuid"`
	HiveName      string                   `json:"hive_name,omitempty"`
	Standalone    bool                     `json:"standalone"`
	Status        string                   `json:"status" enum:"running,succeeded,failed,stopped,expired,incomplete"`
	Error         string                   `json:"error,omitempty"`
	StopRequested bool                     `json:"stop_requested"`
	Reboot        string                   `json:"reboot"`
	MaxNodes      int                      `json:"max_nodes_per_run" doc:"The node limit the run started with; 0 is every node."`
	Pct           int                      `json:"maintenance_pct" doc:"The failure budget the run started with."`
	WindowStart   string                   `json:"window_start" format:"date-time"`
	WindowEnd     string                   `json:"window_end" format:"date-time"`
	StartedAt     string                   `json:"started_at" format:"date-time"`
	FinishedAt    string                   `json:"finished_at,omitempty" format:"date-time"`
	DrainMode     string                   `json:"drain_mode" enum:"off,return-home,one-way" doc:"The drain mode the run started with."`
	Counts        MaintenanceRunCounts     `json:"counts"`
	Nodes         []MaintenanceRunNodeView `json:"nodes" doc:"Every node's turn, in order. Empty when the list is asked for a summary."`
}

// MaintenanceRunCounts tallies a run's nodes by outcome, so a list of runs can
// say what each did without carrying every node.
type MaintenanceRunCounts struct {
	Total     int `json:"total"`
	Upgraded  int `json:"upgraded" doc:"Nodes whose turn finished: upgraded, or found nothing to upgrade."`
	Failed    int `json:"failed"`
	Skipped   int `json:"skipped"`
	Upgrading int `json:"upgrading"`
	Pending   int `json:"pending"`
}

type ListMaintenanceRunsRequest struct {
	Limit      int    `query:"limit" minimum:"1" maximum:"100" default:"20"`
	HiveID     string `query:"hive_id" format:"uuid" doc:"Only runs in this cluster."`
	Standalone bool   `query:"standalone" doc:"Only runs over hypervisors in no cluster. Ignored with hive_id."`
	Status     string `query:"status" enum:"running,succeeded,failed,stopped,expired,incomplete" doc:"Only runs that ended this way (or are running)."`
	Before     string `query:"before" format:"date-time" doc:"Only runs that started before this instant: pass the previous page's next_before to page back."`
	Summary    bool   `query:"summary" doc:"Leave each run's nodes out and keep only their counts, for a list of many runs."`
}

type ListMaintenanceRunsResponse struct {
	Body struct {
		Runs []MaintenanceRunView `json:"runs"`
		// NextBefore is set when there are older runs: the started_at of the
		// last run here, to pass back as before.
		NextBefore string `json:"next_before,omitempty" format:"date-time"`
	}
}

type MaintenanceRunIDRequest struct {
	ID string `path:"id" format:"uuid"`
}

type MaintenanceRunResponse struct{ Body MaintenanceRunView }

// MaintenanceStrikesView is a hypervisor with maintenance failures that still
// count. Flagged ones are skipped by every run until acknowledged.
type MaintenanceStrikesView struct {
	HypervisorID string `json:"hypervisor_id" format:"uuid"`
	Name         string `json:"name"`
	HiveID       string `json:"hive_id,omitempty" format:"uuid"`
	Strikes      int    `json:"strikes" doc:"Maintenance runs in a row in which its upgrade started and then failed."`
	Flagged      bool   `json:"flagged" doc:"Maintenance skips it until an admin acknowledges it."`
	LatestAt     string `json:"latest_at" format:"date-time"`
	LatestReason string `json:"latest_reason"`
	LatestRunID  string `json:"latest_run_id" format:"uuid"`
	Schedulable  bool   `json:"schedulable" doc:"False while it is still cordoned. Acknowledging does not uncordon it."`
}

type ListMaintenanceStrikesResponse struct {
	Body struct {
		Hypervisors []MaintenanceStrikesView `json:"hypervisors"`
	}
}

type AcknowledgeMaintenanceRequest struct {
	ID string `path:"id" format:"uuid"`
}

type AcknowledgeMaintenanceResponse struct {
	Body struct {
		HypervisorID   string `json:"hypervisor_id" format:"uuid"`
		Cleared        int    `json:"cleared" doc:"How many strikes the acknowledgement cleared."`
		AcknowledgedAt string `json:"acknowledged_at" format:"date-time"`
	}
}

func registerMaintenance(
	hapi huma.API,
	tenantDB func(ctx context.Context, orgID uuid.UUID) (*gorm.DB, error),
	member, admin func(ctx context.Context) (*apimiddleware.Principal, error),
) {
	registerMaintenanceHold(hapi, tenantDB, admin)

	// open resolves the caller and their tenant database in one step. Every
	// query below runs against that database, which IS the organization — a
	// schedule or run id from another organization is simply not found.
	open := func(ctx context.Context, role func(context.Context) (*apimiddleware.Principal, error)) (
		*apimiddleware.Principal, *gorm.DB, error) {
		p, err := role(ctx)
		if err != nil {
			return nil, nil, err
		}
		db, err := tenantDB(ctx, p.OrganizationID)
		if err != nil {
			return nil, nil, err
		}
		return p, db.WithContext(ctx), nil
	}

	huma.Register(hapi, huma.Operation{
		OperationID: "fleet-maintenance-schedules-list",
		Method:      http.MethodGet,
		Path:        "/fleet/maintenance/schedules",
		Summary:     "List maintenance windows",
		Tags:        []string{"Fleet"},
		Security:    apimiddleware.SecurityUserOrKey,
	}, func(ctx context.Context, _ *struct{}) (*ListMaintenanceSchedulesResponse, error) {
		_, db, err := open(ctx, member)
		if err != nil {
			return nil, err
		}
		var rows []tenant.MaintenanceSchedule
		if err := db.Order("standalone, name, created_at").Find(&rows).Error; err != nil {
			return nil, mapErr(ctx, err)
		}
		names, err := hiveNames(db)
		if err != nil {
			return nil, mapErr(ctx, err)
		}
		out := &ListMaintenanceSchedulesResponse{}
		out.Body.Schedules = make([]MaintenanceScheduleView, 0, len(rows))
		now := time.Now().UTC()
		for _, s := range rows {
			out.Body.Schedules = append(out.Body.Schedules, scheduleView(s, names, now))
		}
		return out, nil
	})

	huma.Register(hapi, huma.Operation{
		OperationID:   "fleet-maintenance-schedules-create",
		Method:        http.MethodPost,
		Path:          "/fleet/maintenance/schedules",
		Summary:       "Schedule a maintenance window",
		DefaultStatus: http.StatusCreated,
		Description: "In each window the control plane dist-upgrades the scope's hypervisors ONE AT " +
			"A TIME: it cordons the node, queues the upgrade, waits for the node to come back " +
			"(agent heartbeating, and in a cluster, quorate), hands the cordon back, then moves on. " +
			"A node that fails or does not come back in time stays cordoned. By default it also " +
			"stops the run; with maintenance_pct set, the run carries on, one node at a time, " +
			"until failures exceed that share of max_nodes_per_run (or of the scope). A node " +
			"whose upgrade failed in two runs in a row is skipped until an admin acknowledges " +
			"it.\n\n" +
			"A window GRANTS GUEST DOWNTIME: guests on a node reboot with it. It lifts no other " +
			"condition of the upgrade gate — a stale observation or a reboot that would cost the " +
			"cluster quorum still refuses, at that node's turn.\n\n" +
			"Machines with no agent, an offline agent, or a departure under way are skipped with " +
			"the reason, and do not stop the run.",
		Tags:     []string{"Fleet"},
		Security: apimiddleware.SecurityUserOrKey,
	}, func(ctx context.Context, in *CreateMaintenanceScheduleRequest) (*MaintenanceScheduleResponse, error) {
		p, db, err := open(ctx, admin)
		if err != nil {
			return nil, err
		}
		s := tenant.MaintenanceSchedule{Standalone: in.Body.Standalone, CreatedByID: p.UserID}
		if in.Body.HiveID != "" {
			id, err := uuid.Parse(in.Body.HiveID)
			if err != nil {
				return nil, huma.Error422UnprocessableEntity("invalid hive_id")
			}
			if err := db.First(&tenant.Hive{}, "id = ?", id).Error; err != nil {
				if errors.Is(err, gorm.ErrRecordNotFound) {
					return nil, huma.Error404NotFound("no such cluster")
				}
				return nil, mapErr(ctx, err)
			}
			s.HiveID = &id
		}
		now := time.Now().UTC()
		if err := applyScheduleInput(&s, in.Body.MaintenanceScheduleInput, now); err != nil {
			return nil, err
		}
		if err := checkDrainTargets(ctx, db, s); err != nil {
			return nil, err
		}
		if err := db.Create(&s).Error; err != nil {
			return nil, mapErr(ctx, err)
		}
		auditOK(ctx, db, p, tenant.AuditMaintenanceScheduleCreate, scheduleTargetKind(s),
			scheduleTargetID(s), scheduleAuditMeta(s))
		names, err := hiveNames(db)
		if err != nil {
			return nil, mapErr(ctx, err)
		}
		return &MaintenanceScheduleResponse{Body: scheduleView(s, names, now)}, nil
	})

	huma.Register(hapi, huma.Operation{
		OperationID: "fleet-maintenance-schedules-update",
		Method:      http.MethodPut,
		Path:        "/fleet/maintenance/schedules/{id}",
		Summary:     "Change a maintenance window",
		Description: "Replaces the window. The scope cannot be changed — delete and recreate. A run " +
			"already in progress keeps the window it started with.",
		Tags:     []string{"Fleet"},
		Security: apimiddleware.SecurityUserOrKey,
	}, func(ctx context.Context, in *UpdateMaintenanceScheduleRequest) (*MaintenanceScheduleResponse, error) {
		p, db, err := open(ctx, admin)
		if err != nil {
			return nil, err
		}
		s, err := findSchedule(ctx, db, in.ID)
		if err != nil {
			return nil, err
		}
		now := time.Now().UTC()
		if err := applyScheduleInput(&s, in.Body, now); err != nil {
			return nil, err
		}
		if err := checkDrainTargets(ctx, db, s); err != nil {
			return nil, err
		}
		// Select every editable column by name: Save would do, but naming them
		// keeps the scope columns out of any update this handler issues.
		if err := db.Model(&tenant.MaintenanceSchedule{}).Where("id = ?", s.ID).
			Select("name", "kind", "weekdays", "start_time", "timezone", "once_at",
				"duration_minutes", "reboot", "enabled", "max_nodes_per_run", "maintenance_pct",
				"drain_mode", "drain_targets", "drain_bwlimit_mib", "migration_network").
			Updates(&s).Error; err != nil {
			return nil, mapErr(ctx, err)
		}
		auditOK(ctx, db, p, tenant.AuditMaintenanceScheduleUpdate, scheduleTargetKind(s),
			scheduleTargetID(s), scheduleAuditMeta(s))
		names, err := hiveNames(db)
		if err != nil {
			return nil, mapErr(ctx, err)
		}
		return &MaintenanceScheduleResponse{Body: scheduleView(s, names, now)}, nil
	})

	huma.Register(hapi, huma.Operation{
		OperationID:   "fleet-maintenance-schedules-delete",
		Method:        http.MethodDelete,
		Path:          "/fleet/maintenance/schedules/{id}",
		Summary:       "Delete a maintenance window",
		Description:   "A run already in progress is not stopped by this — stop it separately. Past runs are kept.",
		DefaultStatus: http.StatusNoContent,
		Tags:          []string{"Fleet"},
		Security:      apimiddleware.SecurityUserOrKey,
	}, func(ctx context.Context, in *MaintenanceScheduleIDRequest) (*struct{}, error) {
		p, db, err := open(ctx, admin)
		if err != nil {
			return nil, err
		}
		s, err := findSchedule(ctx, db, in.ID)
		if err != nil {
			return nil, err
		}
		if err := db.Delete(&tenant.MaintenanceSchedule{}, "id = ?", s.ID).Error; err != nil {
			return nil, mapErr(ctx, err)
		}
		auditOK(ctx, db, p, tenant.AuditMaintenanceScheduleDelete, scheduleTargetKind(s),
			scheduleTargetID(s), scheduleAuditMeta(s))
		return nil, nil
	})

	huma.Register(hapi, huma.Operation{
		OperationID: "fleet-maintenance-runs-list",
		Method:      http.MethodGet,
		Path:        "/fleet/maintenance/runs",
		Summary:     "List recent maintenance runs",
		Description: "Newest first, with every node's turn: what happened, and why a node was skipped, failed or left cordoned.",
		Tags:        []string{"Fleet"},
		Security:    apimiddleware.SecurityUserOrKey,
	}, func(ctx context.Context, in *ListMaintenanceRunsRequest) (*ListMaintenanceRunsResponse, error) {
		_, db, err := open(ctx, member)
		if err != nil {
			return nil, err
		}
		limit := in.Limit
		if limit <= 0 || limit > 100 {
			limit = 20
		}
		q := db.Preload("Nodes", func(q *gorm.DB) *gorm.DB { return q.Order("position") })
		switch {
		case in.HiveID != "":
			id, perr := uuid.Parse(in.HiveID)
			if perr != nil {
				return nil, huma.Error422UnprocessableEntity("hive_id is not a uuid")
			}
			q = q.Where("hive_id = ?", id)
		case in.Standalone:
			q = q.Where("standalone")
		}
		if in.Status != "" {
			q = q.Where("status = ?", in.Status)
		}
		if in.Before != "" {
			before, perr := time.Parse(time.RFC3339, in.Before)
			if perr != nil {
				return nil, huma.Error422UnprocessableEntity("before is not an RFC 3339 time")
			}
			q = q.Where("started_at < ?", before)
		}
		// One more than asked for, to know whether there is an older page.
		var runs []tenant.MaintenanceRun
		if err := q.Order("started_at DESC").Limit(limit + 1).Find(&runs).Error; err != nil {
			return nil, mapErr(ctx, err)
		}
		meta, err := loadRunMeta(db)
		if err != nil {
			return nil, mapErr(ctx, err)
		}
		out := &ListMaintenanceRunsResponse{}
		if len(runs) > limit {
			runs = runs[:limit]
			out.Body.NextBefore = runs[len(runs)-1].StartedAt.UTC().Format(time.RFC3339Nano)
		}
		out.Body.Runs = make([]MaintenanceRunView, 0, len(runs))
		for _, r := range runs {
			v := runView(r, meta)
			if in.Summary {
				v.Nodes = []MaintenanceRunNodeView{}
			}
			out.Body.Runs = append(out.Body.Runs, v)
		}
		return out, nil
	})

	huma.Register(hapi, huma.Operation{
		OperationID: "fleet-maintenance-runs-get",
		Method:      http.MethodGet,
		Path:        "/fleet/maintenance/runs/{id}",
		Summary:     "Get one maintenance run",
		Description: "The run with every node's turn: status, step, reason, task and timings.",
		Tags:        []string{"Fleet"},
		Security:    apimiddleware.SecurityUserOrKey,
	}, func(ctx context.Context, in *MaintenanceRunIDRequest) (*MaintenanceRunResponse, error) {
		_, db, err := open(ctx, member)
		if err != nil {
			return nil, err
		}
		id, err := uuid.Parse(in.ID)
		if err != nil {
			return nil, huma.Error422UnprocessableEntity("id is not a uuid")
		}
		var run tenant.MaintenanceRun
		if err := db.Preload("Nodes", func(q *gorm.DB) *gorm.DB { return q.Order("position") }).
			First(&run, "id = ?", id).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return nil, huma.Error404NotFound("no such maintenance run")
			}
			return nil, mapErr(ctx, err)
		}
		meta, err := loadRunMeta(db)
		if err != nil {
			return nil, mapErr(ctx, err)
		}
		return &MaintenanceRunResponse{Body: runView(run, meta)}, nil
	})

	huma.Register(hapi, huma.Operation{
		OperationID: "fleet-maintenance-runs-stop",
		Method:      http.MethodPost,
		Path:        "/fleet/maintenance/runs/{id}/stop",
		Summary:     "Stop a maintenance run",
		Description: "Stops the run AFTER the node in flight. That node's upgrade is not aborted — a " +
			"host part-way through a reboot is not something the control plane can take back — " +
			"and it is still watched until it is back or its deadline passes. No further node starts.",
		Tags:     []string{"Fleet"},
		Security: apimiddleware.SecurityUserOrKey,
	}, func(ctx context.Context, in *MaintenanceRunIDRequest) (*MaintenanceRunResponse, error) {
		p, db, err := open(ctx, admin)
		if err != nil {
			return nil, err
		}
		id, err := uuid.Parse(in.ID)
		if err != nil {
			return nil, huma.Error422UnprocessableEntity("invalid run id")
		}
		res := db.Model(&tenant.MaintenanceRun{}).
			Where("id = ? AND status = ?", id, tenant.MaintenanceRunRunning).
			Update("stop_requested", true)
		if res.Error != nil {
			return nil, mapErr(ctx, res.Error)
		}
		var run tenant.MaintenanceRun
		if err := db.Preload("Nodes", func(q *gorm.DB) *gorm.DB { return q.Order("position") }).
			First(&run, "id = ?", id).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return nil, huma.Error404NotFound("no such maintenance run")
			}
			return nil, mapErr(ctx, err)
		}
		if res.RowsAffected == 0 {
			return nil, huma.Error409Conflict("this run has already finished (" + run.Status + ")")
		}
		auditOK(ctx, db, p, tenant.AuditMaintenanceRunStop, scheduleTargetKind(
			tenant.MaintenanceSchedule{HiveID: run.HiveID}), run.HiveID,
			map[string]any{"run_id": run.ID.String()})
		meta, err := loadRunMeta(db)
		if err != nil {
			return nil, mapErr(ctx, err)
		}
		return &MaintenanceRunResponse{Body: runView(run, meta)}, nil
	})

	huma.Register(hapi, huma.Operation{
		OperationID: "fleet-maintenance-strikes-list",
		Method:      http.MethodGet,
		Path:        "/fleet/maintenance/strikes",
		Summary:     "List hypervisors with maintenance failures",
		Description: "Every hypervisor whose upgrade started and then failed in a maintenance run " +
			"with no successful maintenance or acknowledgement since. Flagged ones (two in a row) " +
			"are skipped by every run until an admin acknowledges them.",
		Tags:     []string{"Fleet"},
		Security: apimiddleware.SecurityUserOrKey,
	}, func(ctx context.Context, _ *struct{}) (*ListMaintenanceStrikesResponse, error) {
		_, db, err := open(ctx, member)
		if err != nil {
			return nil, err
		}
		strikes, err := repo.LoadMaintenanceStrikes(ctx, db)
		if err != nil {
			return nil, mapErr(ctx, err)
		}
		out := &ListMaintenanceStrikesResponse{}
		out.Body.Hypervisors = []MaintenanceStrikesView{}
		if len(strikes) == 0 {
			return out, nil
		}
		ids := make([]uuid.UUID, 0, len(strikes))
		for id := range strikes {
			ids = append(ids, id)
		}
		var hvs []tenant.Hypervisor
		if err := db.Where("id IN ?", ids).Order("coalesce(name, address), id").
			Find(&hvs).Error; err != nil {
			return nil, mapErr(ctx, err)
		}
		for _, hv := range hvs {
			s := strikes[hv.ID]
			v := MaintenanceStrikesView{
				HypervisorID: hv.ID.String(), Name: hypervisorName(hv), Strikes: s.Count,
				Flagged: s.Flagged(), LatestAt: s.LatestAt.UTC().Format(time.RFC3339),
				LatestReason: s.LatestReason, LatestRunID: s.LatestRunID.String(),
				Schedulable: hv.Schedulable,
			}
			if hv.HiveID != nil {
				v.HiveID = hv.HiveID.String()
			}
			out.Body.Hypervisors = append(out.Body.Hypervisors, v)
		}
		return out, nil
	})

	huma.Register(hapi, huma.Operation{
		OperationID: "fleet-maintenance-acknowledge",
		Method:      http.MethodPost,
		Path:        "/fleet/hypervisors/{id}/maintenance/acknowledge",
		Summary:     "Acknowledge a hypervisor's maintenance failures",
		Description: "Clears the strikes maintenance counts against this hypervisor, so the next " +
			"window tries it again. It does NOT uncordon it: a node a failed run left cordoned " +
			"stays cordoned until a window upgrades it successfully or somebody uncordons it. " +
			"Refused with 409 when there is nothing to acknowledge.",
		Tags:     []string{"Fleet"},
		Security: apimiddleware.SecurityUserOrKey,
	}, func(ctx context.Context, in *AcknowledgeMaintenanceRequest) (*AcknowledgeMaintenanceResponse, error) {
		p, db, err := open(ctx, admin)
		if err != nil {
			return nil, err
		}
		id, err := uuid.Parse(in.ID)
		if err != nil {
			return nil, huma.Error422UnprocessableEntity("invalid hypervisor id")
		}
		now := time.Now().UTC()
		var cleared repo.MaintenanceStrikes
		var hv tenant.Hypervisor
		err = db.Transaction(func(tx *gorm.DB) error {
			// Locked, so two acknowledgements of the same node serialise and the
			// second sees nothing left to clear.
			if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
				First(&hv, "id = ?", id).Error; err != nil {
				return err
			}
			strikes, err := repo.LoadMaintenanceStrikes(ctx, tx, hv.ID)
			if err != nil {
				return err
			}
			cleared = strikes[hv.ID]
			if cleared.Count == 0 {
				return errNothingToAcknowledge
			}
			// The timestamp only: schedulable is not written here (R12).
			return tx.Model(&tenant.Hypervisor{}).Where("id = ?", hv.ID).
				Update("maintenance_acknowledged_at", now).Error
		})
		switch {
		case errors.Is(err, gorm.ErrRecordNotFound):
			return nil, huma.Error404NotFound("no such hypervisor")
		case errors.Is(err, errNothingToAcknowledge):
			return nil, huma.Error409Conflict(
				"this hypervisor has no maintenance failures to acknowledge")
		case err != nil:
			return nil, mapErr(ctx, err)
		}
		auditOK(ctx, db, p, tenant.AuditMaintenanceAcknowledge, tenant.AuditTargetHypervisor,
			&hv.ID, map[string]any{
				"hypervisor_id": hv.ID.String(), "strikes_cleared": cleared.Count,
				"was_flagged": cleared.Flagged(), "latest_reason": cleared.LatestReason,
				"latest_run_id": cleared.LatestRunID.String(),
			})
		out := &AcknowledgeMaintenanceResponse{}
		out.Body.HypervisorID, out.Body.Cleared = hv.ID.String(), cleared.Count
		out.Body.AcknowledgedAt = now.Format(time.RFC3339)
		return out, nil
	})
}

var errNothingToAcknowledge = errors.New("nothing to acknowledge")

type MaintenanceHoldRequest struct {
	ID   string `path:"id" format:"uuid"`
	Body struct {
		Reason string `json:"reason" minLength:"1" maxLength:"500" doc:"Why this host is excluded, e.g. 'carries the edge firewalls'. Shown on every run that skips it."`
	}
}

type MaintenanceReleaseRequest struct {
	ID string `path:"id" format:"uuid"`
}

type MaintenanceHoldResponse struct {
	Body struct {
		HypervisorID string `json:"hypervisor_id" format:"uuid"`
		HeldAt       string `json:"held_at,omitempty" format:"date-time" doc:"Absent once released."`
		Reason       string `json:"reason,omitempty"`
	}
}

// registerMaintenanceHold is taking one host out of automated maintenance and
// putting it back. Admin-only, like every other maintenance write: a release
// lets a window reboot the host again.
func registerMaintenanceHold(
	hapi huma.API,
	tenantDB func(ctx context.Context, orgID uuid.UUID) (*gorm.DB, error),
	admin func(ctx context.Context) (*apimiddleware.Principal, error),
) {
	open := func(ctx context.Context, raw string) (*apimiddleware.Principal, *gorm.DB, uuid.UUID, error) {
		p, err := admin(ctx)
		if err != nil {
			return nil, nil, uuid.Nil, err
		}
		id, err := uuid.Parse(raw)
		if err != nil {
			return nil, nil, uuid.Nil, huma.Error422UnprocessableEntity("invalid hypervisor id")
		}
		db, err := tenantDB(ctx, p.OrganizationID)
		if err != nil {
			return nil, nil, uuid.Nil, err
		}
		return p, db.WithContext(ctx), id, nil
	}

	huma.Register(hapi, huma.Operation{
		OperationID: "fleet-maintenance-hold",
		Method:      http.MethodPut,
		Path:        "/fleet/hypervisors/{id}/maintenance/hold",
		Summary:     "Exclude a hypervisor from automated maintenance",
		Description: "Every maintenance window skips this host, with the reason, until the hold is " +
			"released, and it is never chosen as a drain target for another node's guests. A node " +
			"already being upgraded when the hold is placed is allowed to finish. A manual upgrade " +
			"is not blocked. Holding a held host replaces the reason and keeps the original time.",
		Tags:     []string{"Fleet"},
		Security: apimiddleware.SecurityUserOrKey,
	}, func(ctx context.Context, in *MaintenanceHoldRequest) (*MaintenanceHoldResponse, error) {
		p, db, id, err := open(ctx, in.ID)
		if err != nil {
			return nil, err
		}
		reason := strings.TrimSpace(in.Body.Reason)
		if reason == "" {
			return nil, huma.Error422UnprocessableEntity("a hold needs a reason: it is shown on " +
				"every run that skips this host")
		}
		// coalesce keeps the original instant when only the reason changes: "held
		// since" is when the host stopped being maintained, not the last edit.
		var hv tenant.Hypervisor
		res := db.Model(&hv).Clauses(clause.Returning{}).Where("id = ?", id).
			Updates(map[string]any{
				"maintenance_hold_at":     gorm.Expr("coalesce(maintenance_hold_at, now())"),
				"maintenance_hold_reason": reason,
				"maintenance_hold_by_id":  p.UserID,
			})
		if res.Error != nil {
			return nil, mapErr(ctx, res.Error)
		}
		if res.RowsAffected == 0 {
			return nil, huma.Error404NotFound("no such hypervisor")
		}
		auditOK(ctx, db, p, tenant.AuditMaintenanceHold, tenant.AuditTargetHypervisor, &id,
			map[string]any{"hypervisor_id": id.String(), "reason": reason})
		out := &MaintenanceHoldResponse{}
		out.Body.HypervisorID, out.Body.Reason = id.String(), reason
		if hv.MaintenanceHoldAt != nil {
			out.Body.HeldAt = hv.MaintenanceHoldAt.UTC().Format(time.RFC3339)
		}
		return out, nil
	})

	huma.Register(hapi, huma.Operation{
		OperationID: "fleet-maintenance-release",
		Method:      http.MethodDelete,
		Path:        "/fleet/hypervisors/{id}/maintenance/hold",
		Summary:     "Return a hypervisor to automated maintenance",
		Description: "Releases a maintenance hold: the next window that covers this host includes " +
			"it again. Refused with 409 when the host is not on hold.",
		Tags:     []string{"Fleet"},
		Security: apimiddleware.SecurityUserOrKey,
	}, func(ctx context.Context, in *MaintenanceReleaseRequest) (*MaintenanceHoldResponse, error) {
		p, db, id, err := open(ctx, in.ID)
		if err != nil {
			return nil, err
		}
		var released tenant.Hypervisor
		err = db.Transaction(func(tx *gorm.DB) error {
			// Locked, so the reason audited is the one actually released.
			if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
				First(&released, "id = ?", id).Error; err != nil {
				return err
			}
			if released.MaintenanceHoldAt == nil {
				return errNotHeld
			}
			return tx.Model(&tenant.Hypervisor{}).Where("id = ?", id).Updates(map[string]any{
				"maintenance_hold_at": nil, "maintenance_hold_reason": "",
				"maintenance_hold_by_id": nil,
			}).Error
		})
		switch {
		case errors.Is(err, gorm.ErrRecordNotFound):
			return nil, huma.Error404NotFound("no such hypervisor")
		case errors.Is(err, errNotHeld):
			return nil, huma.Error409Conflict("this hypervisor is not on maintenance hold")
		case err != nil:
			return nil, mapErr(ctx, err)
		}
		auditOK(ctx, db, p, tenant.AuditMaintenanceRelease, tenant.AuditTargetHypervisor, &id,
			map[string]any{"hypervisor_id": id.String(), "reason": released.MaintenanceHoldReason,
				"held_since": released.MaintenanceHoldAt.UTC().Format(time.RFC3339)})
		out := &MaintenanceHoldResponse{}
		out.Body.HypervisorID = id.String()
		return out, nil
	})
}

var errNotHeld = errors.New("not on maintenance hold")

func hypervisorName(hv tenant.Hypervisor) string {
	if hv.Name != nil && *hv.Name != "" {
		return *hv.Name
	}
	return hv.Address
}

// applyScheduleInput copies the editable fields and validates the result.
func applyScheduleInput(s *tenant.MaintenanceSchedule, in MaintenanceScheduleInput, now time.Time) error {
	s.Name = strings.TrimSpace(in.Name)
	s.Kind = in.Kind
	s.DurationMinutes = in.DurationMinutes
	s.Reboot = in.Reboot
	if s.Reboot == "" {
		s.Reboot = tenant.RebootIfNeeded
	}
	s.Enabled = in.Enabled
	s.MaxNodesPerRun, s.MaintenancePct = in.MaxNodesPerRun, in.MaintenancePct
	s.DrainMode = in.DrainMode
	if s.DrainMode == "off" {
		s.DrainMode = tenant.DrainOff
	}
	s.DrainTargets = nil
	for _, t := range in.DrainTargets {
		id, err := uuid.Parse(t)
		if err != nil {
			return huma.Error422UnprocessableEntity("drain_targets: " + t + " is not a hypervisor id")
		}
		s.DrainTargets = append(s.DrainTargets, id)
	}
	s.DrainBwlimitMiB, s.MigrationNetwork = in.DrainBwlimit, strings.TrimSpace(in.MigrationNet)
	s.Weekdays, s.StartTime, s.Timezone, s.OnceAt = 0, "", "", nil
	switch in.Kind {
	case tenant.MaintenanceRecurring:
		for _, d := range in.Weekdays {
			if d < 0 || d > 6 {
				return huma.Error422UnprocessableEntity(tenant.ErrMaintenanceWeekdays.Error())
			}
			s.Weekdays |= 1 << d
		}
		s.StartTime, s.Timezone = in.StartTime, in.Timezone
	case tenant.MaintenanceOnce:
		if in.OnceAt != nil {
			at := in.OnceAt.UTC().Truncate(time.Minute)
			s.OnceAt = &at
		}
	}
	if err := tenant.ValidateMaintenanceSchedule(*s); err != nil {
		return huma.Error422UnprocessableEntity(err.Error())
	}
	if s.Kind == tenant.MaintenanceOnce && s.Enabled && !s.OnceAt.Add(s.Duration()).After(now) {
		return huma.Error422UnprocessableEntity("that window has already closed")
	}
	return nil
}

func findSchedule(ctx context.Context, db *gorm.DB, raw string) (tenant.MaintenanceSchedule, error) {
	var s tenant.MaintenanceSchedule
	id, err := uuid.Parse(raw)
	if err != nil {
		return s, huma.Error422UnprocessableEntity("invalid schedule id")
	}
	if err := db.First(&s, "id = ?", id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return s, huma.Error404NotFound("no such maintenance window")
		}
		return s, mapErr(ctx, err)
	}
	return s, nil
}

func hiveNames(db *gorm.DB) (map[uuid.UUID]string, error) {
	var hives []tenant.Hive
	if err := db.Select("id", "name").Find(&hives).Error; err != nil {
		return nil, err
	}
	out := make(map[uuid.UUID]string, len(hives))
	for _, h := range hives {
		out[h.ID] = h.Name
	}
	return out, nil
}

// runMeta is what a run view names but a run row does not carry: its window's
// name and kind, and its cluster's name.
type runMeta struct {
	schedules map[uuid.UUID]tenant.MaintenanceSchedule
	hives     map[uuid.UUID]string
}

func loadRunMeta(db *gorm.DB) (runMeta, error) {
	var rows []tenant.MaintenanceSchedule
	if err := db.Select("id", "name", "kind").Find(&rows).Error; err != nil {
		return runMeta{}, err
	}
	m := runMeta{schedules: make(map[uuid.UUID]tenant.MaintenanceSchedule, len(rows))}
	for _, s := range rows {
		m.schedules[s.ID] = s
	}
	hives, err := hiveNames(db)
	if err != nil {
		return runMeta{}, err
	}
	m.hives = hives
	return m, nil
}

func scheduleTargetKind(s tenant.MaintenanceSchedule) string {
	if s.HiveID != nil {
		return tenant.AuditTargetHive
	}
	return tenant.AuditTargetFleet
}

func scheduleTargetID(s tenant.MaintenanceSchedule) *uuid.UUID { return s.HiveID }

func scheduleAuditMeta(s tenant.MaintenanceSchedule) map[string]any {
	m := map[string]any{
		"schedule_id": s.ID.String(), "name": s.Name, "kind": s.Kind,
		"duration_minutes": s.DurationMinutes, "reboot": s.Reboot, "enabled": s.Enabled,
		"standalone": s.Standalone, "max_nodes_per_run": s.MaxNodesPerRun,
		"maintenance_pct": s.MaintenancePct,
	}
	if s.Kind == tenant.MaintenanceRecurring {
		m["weekdays"], m["start_time"], m["timezone"] = weekdayList(s.Weekdays), s.StartTime, s.Timezone
	} else if s.OnceAt != nil {
		m["once_at"] = s.OnceAt.UTC().Format(time.RFC3339)
	}
	return m
}

func weekdayList(mask int) []int {
	out := []int{}
	for d := range 7 {
		if mask&(1<<d) != 0 {
			out = append(out, d)
		}
	}
	return out
}

func scheduleView(s tenant.MaintenanceSchedule, hives map[uuid.UUID]string, now time.Time) MaintenanceScheduleView {
	v := MaintenanceScheduleView{
		ID: s.ID.String(), Standalone: s.Standalone, Name: s.Name, Kind: s.Kind,
		Weekdays: weekdayList(s.Weekdays), StartTime: s.StartTime, Timezone: s.Timezone,
		DurationMinutes: s.DurationMinutes, Reboot: s.Reboot, Enabled: s.Enabled,
		MaxNodesPerRun: s.MaxNodesPerRun, MaintenancePct: s.MaintenancePct,
		DrainMode: drainModeView(s.DrainMode), DrainTargets: uuidStrings(s.DrainTargets),
		DrainBwlimit: s.DrainBwlimitMiB, MigrationNet: s.MigrationNetwork,
		NextOpenings: []string{},
	}
	if s.HiveID != nil {
		v.HiveID, v.HiveName = s.HiveID.String(), hives[*s.HiveID]
	}
	if s.OnceAt != nil {
		v.OnceAt = s.OnceAt.UTC().Format(time.RFC3339)
	}
	if s.LastWindowAt != nil {
		v.LastWindowAt = s.LastWindowAt.UTC().Format(time.RFC3339)
	}
	if s.Enabled {
		_, v.OpenNow = s.WindowAt(now)
		for _, t := range s.NextOpenings(now, 3) {
			v.NextOpenings = append(v.NextOpenings, t.Format(time.RFC3339))
		}
	}
	return v
}

func runView(r tenant.MaintenanceRun, meta runMeta) MaintenanceRunView {
	ts := func(t *time.Time) string {
		if t == nil {
			return ""
		}
		return t.UTC().Format(time.RFC3339)
	}
	v := MaintenanceRunView{
		ID: r.ID.String(), Standalone: r.Standalone, Status: r.Status, Error: r.Error,
		StopRequested: r.StopRequested, Reboot: r.Reboot,
		MaxNodes: r.MaxNodesPerRun, Pct: r.MaintenancePct, DrainMode: drainModeView(r.DrainMode),
		WindowStart: ts(&r.WindowStart), WindowEnd: ts(&r.WindowEnd), StartedAt: ts(&r.StartedAt),
		FinishedAt: ts(r.FinishedAt), Nodes: make([]MaintenanceRunNodeView, 0, len(r.Nodes)),
	}
	if r.ScheduleID != nil {
		v.ScheduleID = r.ScheduleID.String()
		if s, ok := meta.schedules[*r.ScheduleID]; ok {
			v.ScheduleName = s.Name
			v.Trigger = "scheduled"
			if s.Kind == tenant.MaintenanceOnce {
				v.Trigger = "one-off"
			}
		}
	}
	if r.HiveID != nil {
		v.HiveID, v.HiveName = r.HiveID.String(), meta.hives[*r.HiveID]
	}
	v.Counts.Total = len(r.Nodes)
	for _, n := range r.Nodes {
		switch n.Status {
		case tenant.MaintenanceNodeSucceeded:
			v.Counts.Upgraded++
		case tenant.MaintenanceNodeFailed:
			v.Counts.Failed++
		case tenant.MaintenanceNodeSkipped:
			v.Counts.Skipped++
		case tenant.MaintenanceNodeUpgrading:
			v.Counts.Upgrading++
		default:
			v.Counts.Pending++
		}
	}
	for _, n := range r.Nodes {
		nv := MaintenanceRunNodeView{
			HypervisorID: n.HypervisorID.String(), Name: n.Name, Status: n.Status, Reason: n.Reason,
			Step: n.Step, Migrations: migrationViews(n.Migrations),
			LeftCordoned: n.CordonedAt != nil && !n.Restored && n.Status != tenant.MaintenanceNodeUpgrading,
			StartedAt:    ts(n.StartedAt), Deadline: ts(n.Deadline), FinishedAt: ts(n.FinishedAt),
		}
		if n.TaskID != nil {
			nv.TaskID = n.TaskID.String()
		}
		v.Nodes = append(v.Nodes, nv)
	}
	return v
}

// MaintenanceMigrationView is one guest move made for a node's turn.
type MaintenanceMigrationView struct {
	VMID      string `json:"vmid"`
	Name      string `json:"name,omitempty"`
	Type      string `json:"type,omitempty" doc:"qemu or lxc."`
	From      string `json:"from,omitempty"`
	To        string `json:"to,omitempty"`
	Direction string `json:"direction" enum:"out,back"`
	Status    string `json:"status" enum:"moved,failed,refused,absent"`
	Reason    string `json:"reason,omitempty"`
}

func migrationViews(ms []tenant.MaintenanceMigration) []MaintenanceMigrationView {
	out := make([]MaintenanceMigrationView, 0, len(ms))
	for _, m := range ms {
		out = append(out, MaintenanceMigrationView(m))
	}
	return out
}

func drainModeView(m string) string {
	if m == tenant.DrainOff {
		return "off"
	}
	return m
}

func uuidStrings(ids []uuid.UUID) []string {
	out := make([]string, 0, len(ids))
	for _, id := range ids {
		out = append(out, id.String())
	}
	return out
}

// checkDrainTargets refuses a target that is not a hypervisor in the window's
// own cluster: guests can only live-migrate within a cluster, and a target
// elsewhere would make every drain fail at run time instead of now.
func checkDrainTargets(ctx context.Context, db *gorm.DB, s tenant.MaintenanceSchedule) error {
	if len(s.DrainTargets) == 0 {
		return nil
	}
	if s.HiveID == nil {
		return huma.Error422UnprocessableEntity(tenant.ErrMaintenanceDrainStandalone.Error())
	}
	var n int64
	if err := db.WithContext(ctx).Model(&tenant.Hypervisor{}).
		Where("id IN ? AND hive_id = ?", []uuid.UUID(s.DrainTargets), *s.HiveID).
		Count(&n).Error; err != nil {
		return mapErr(ctx, err)
	}
	if int(n) != len(s.DrainTargets) {
		return huma.Error422UnprocessableEntity("drain_targets must all be hypervisors in this " +
			"window's cluster")
	}
	return nil
}
