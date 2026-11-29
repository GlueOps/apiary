package tenant

import (
	"errors"
	"fmt"
	"gorm.io/datatypes"
	"net/netip"
	"strings"
	"time"

	"github.com/google/uuid"
)

// Scheduled maintenance: a window in which the control plane upgrades and
// reboots the hypervisors of one scope, ONE AT A TIME, stopping once more of
// them have failed than the window's budget allows (by default, at the first).
//
// A SCOPE is either one cluster or the STANDALONE POOL — every hypervisor in no
// cluster. The pool exists so that a machine outside a cluster is not a machine
// nobody ever patches; it is resolved when a run starts, so a host that joins a
// cluster moves onto that cluster's schedule without anybody editing either.
//
// The schedule GRANTS GUEST DOWNTIME. That is the operator's decision, made once
// when the window is created, and it is the only condition of the upgrade gate a
// run lifts: staleness and quorum are still checked for every node, at its turn.

// Schedule kinds.
const (
	MaintenanceRecurring = "recurring"
	MaintenanceOnce      = "once"
)

// Bounds on a window. Short enough below that a window is not a typo for a
// minute; bounded above so a window cannot quietly become "always".
const (
	MaintenanceMinDuration = 15 * time.Minute
	MaintenanceMaxDuration = 12 * time.Hour
)

// Run statuses. A run is terminal in every state but running.
const (
	MaintenanceRunRunning   = "running"
	MaintenanceRunSucceeded = "succeeded"
	MaintenanceRunFailed    = "failed"
	MaintenanceRunStopped   = "stopped"
	// MaintenanceRunExpired is a run whose window closed with nodes still to do.
	// Not a failure — nothing went wrong — but not a success either, and the
	// nodes it never reached say so.
	MaintenanceRunExpired = "expired"
	// MaintenanceRunIncomplete is a run that upgraded NO node: every one was
	// skipped (agents restarting, offline, flagged). Like expired, not a failure
	// — nothing was attempted, so nothing broke — but not a success either, and
	// the run's error says why the first node was skipped.
	MaintenanceRunIncomplete = "incomplete"
)

// Run-node statuses.
const (
	MaintenanceNodePending   = "pending"
	MaintenanceNodeUpgrading = "upgrading"
	MaintenanceNodeSucceeded = "succeeded"
	MaintenanceNodeFailed    = "failed"
	MaintenanceNodeSkipped   = "skipped"
)

// MaintenanceMigration is one guest move, as the agent reported it.
type MaintenanceMigration struct {
	VMID      string `json:"vmid"`
	Name      string `json:"name,omitempty"`
	Type      string `json:"type,omitempty"`
	From      string `json:"from,omitempty"`
	To        string `json:"to,omitempty"`
	Direction string `json:"direction"` // out | back
	Status    string `json:"status"`    // moved | failed | refused | absent
	Reason    string `json:"reason,omitempty"`
}

// Steps within an upgrading node's turn.
const (
	// MaintenanceStepAgent: the node's agent is being brought to the control
	// plane's build first, so the OS upgrade runs on today's agent.
	MaintenanceStepAgent = "agent"
	// MaintenanceStepDrain: guests are being moved off the node.
	MaintenanceStepDrain = "drain"
	// MaintenanceStepUpgrade: the dist-upgrade (and reboot) itself.
	MaintenanceStepUpgrade = "upgrade"
	// MaintenanceStepReturn: guests are being moved back to the node.
	MaintenanceStepReturn = "return"
)

// Bounds on the budget. A run of more than a thousand hypervisors is a typo,
// and a budget that tolerates most of the run failing is no budget: by the time
// half the nodes have failed on the same packages, the next one will too.
const (
	MaintenanceMaxNodesPerRun = 1000
	MaintenanceMaxPct         = 50
)

// Strikes is how many maintenance runs in a row a node may fail before every
// later run skips it until an admin acknowledges it.
const MaintenanceStrikeLimit = 2

// MaintenanceBudget is how much of a scope one run may work and how many of
// those nodes may fail. The zero value is the original behaviour: every node,
// stopping at the first failure.
//
// default:0 is safe here, and needed: GORM's Create drops a zero on a field
// with a default: tag and stores the column default instead, which is harmless
// only because the two are the same value. Without a default the migration
// could not add these NOT NULL columns to tables that already have rows. Never
// change the default to anything but zero.
type MaintenanceBudget struct {
	// MaxNodesPerRun is the most nodes one run works; 0 is all of them. The rest
	// are left for the next window, which starts with them.
	MaxNodesPerRun int `gorm:"not null;default:0;check:ck_maintenance_max_nodes,max_nodes_per_run BETWEEN 0 AND 1000" json:"max_nodes_per_run"`
	// MaintenancePct is the failure budget, as a share of the run's planned size:
	// no further node starts once failures exceed it.
	MaintenancePct int `gorm:"not null;default:0;check:ck_maintenance_pct,maintenance_pct BETWEEN 0 AND 50" json:"maintenance_pct"`
}

// PlannedSize is N, the number of nodes the budget is a share of: the node
// limit, capped at what is in scope.
func (b MaintenanceBudget) PlannedSize(inScope int) int {
	if b.MaxNodesPerRun > 0 && b.MaxNodesPerRun < inScope {
		return b.MaxNodesPerRun
	}
	return inScope
}

// Exceeded reports whether `failures` is more than the budget allows of a run
// of n. Integer arithmetic, so 30% of 12 (3.6) tolerates three failures and the
// fourth exceeds it. At 0% the first failure does.
func (b MaintenanceBudget) Exceeded(failures, n int) bool {
	return failures*100 > b.MaintenancePct*n
}

// Drain modes: what happens to a node's guests before it is upgraded.
const (
	// DrainOff: guests go down with the node's reboot, as they always have.
	DrainOff = ""
	// DrainReturnHome: guests are live-migrated to other nodes first, and moved
	// back to their own node once it is upgraded and verified.
	DrainReturnHome = "return-home"
	// DrainOneWay: guests are moved only onto nodes already upgraded in this
	// run, and stay there. Nodes are taken emptiest first.
	DrainOneWay = "one-way"
)

// MaintenanceDrain is whether, and where, a window moves guests off a node
// before upgrading it. Embedded in the schedule and copied onto each run, like
// the budget, so a run keeps the settings it started with.
//
// Every default here equals the Go zero value, which is what makes the
// default: tags safe: GORM leaves a zero value out of an INSERT on a field that
// has one, so the column default applies — and it is the same value. The
// defaults exist so the columns can be added to tables that already have rows.
type MaintenanceDrain struct {
	DrainMode string `gorm:"type:varchar(16);not null;default:'';check:ck_maintenance_drain_mode,drain_mode IN ('','return-home','one-way')" json:"drain_mode,omitempty"`
	// DrainTargets are the hypervisors guests may move to; empty means any
	// other node in the cluster.
	DrainTargets datatypes.JSONSlice[uuid.UUID] `gorm:"type:jsonb;not null;default:'[]'" json:"drain_targets,omitempty"`
	// DrainBwlimitMiB caps each migration, in MiB/s; 0 is no limit.
	DrainBwlimitMiB int `gorm:"column:drain_bwlimit_mib;not null;default:0;check:ck_maintenance_drain_bwlimit,drain_bwlimit_mib BETWEEN 0 AND 100000" json:"drain_bwlimit_mib,omitempty"`
	// MigrationNetwork is the CIDR migrations use; empty is the cluster default.
	MigrationNetwork string `gorm:"type:varchar(64);not null;default:''" json:"migration_network,omitempty"`
}

// A MaintenanceSchedule is one window, recurring or once.
type MaintenanceSchedule struct {
	ID uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`

	// HiveID is the cluster, and NULL is the standalone pool. Standalone is
	// stored as its own flag as well so that "no cluster" is something a caller
	// said rather than something they forgot to say: a schedule created without
	// a hive id would otherwise reboot every unclustered machine in the fleet.
	HiveID     *uuid.UUID `gorm:"type:uuid;index;check:ck_maintenance_schedules_scope,(hive_id IS NULL) = standalone" json:"hive_id,omitempty"`
	Hive       *Hive      `gorm:"foreignKey:HiveID;constraint:OnDelete:CASCADE" json:"-"`
	Standalone bool       `gorm:"not null" json:"standalone"`

	Name string `gorm:"type:varchar(100);not null" json:"name"`
	Kind string `gorm:"type:varchar(16);not null;check:ck_maintenance_schedules_kind,kind IN ('recurring','once')" json:"kind"`

	// Recurring: the weekdays (bit 0 is Sunday, as time.Weekday counts) and the
	// local time the window opens, in Timezone. Stored as wall-clock time and a
	// zone rather than as UTC, because "Sunday at 02:00" means 02:00 in winter
	// AND in summer, and a UTC instant means one of them.
	Weekdays  int    `gorm:"not null" json:"weekdays"`
	StartTime string `gorm:"type:varchar(5);not null" json:"start_time"`
	Timezone  string `gorm:"type:varchar(64);not null" json:"timezone"`

	// Once: the instant the window opens.
	OnceAt *time.Time `gorm:"type:timestamptz" json:"once_at,omitempty"`

	DurationMinutes int `gorm:"not null" json:"duration_minutes"`

	// Reboot is the policy handed to each node's dist-upgrade.
	Reboot string `gorm:"type:varchar(16);not null" json:"reboot"`

	MaintenanceBudget
	MaintenanceDrain

	// No default: tag, deliberately — GORM's Create drops a false on a field that
	// has one and stores the column default instead.
	Enabled bool `gorm:"not null" json:"enabled"`

	// LastWindowAt is the opening of the window that last started a run, so one
	// window starts one run however many ticks land inside it.
	LastWindowAt *time.Time `gorm:"type:timestamptz" json:"last_window_at,omitempty"`

	CreatedByID *uuid.UUID `gorm:"type:uuid" json:"created_by_id,omitempty"`
	CreatedAt   time.Time  `gorm:"type:timestamptz;not null;default:now()" json:"created_at"`
	UpdatedAt   time.Time  `gorm:"type:timestamptz;autoUpdateTime;not null;default:now()" json:"updated_at"`
}

// A MaintenanceRun is one window being worked.
type MaintenanceRun struct {
	ID uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`

	// SET NULL rather than CASCADE: deleting a schedule must not delete the
	// record of what it did to the fleet.
	ScheduleID *uuid.UUID           `gorm:"type:uuid;index" json:"schedule_id,omitempty"`
	Schedule   *MaintenanceSchedule `gorm:"foreignKey:ScheduleID;constraint:OnDelete:SET NULL" json:"-"`
	// The scope, copied from the schedule when the run started. A cluster's runs
	// go when the cluster does.
	HiveID     *uuid.UUID `gorm:"type:uuid;index" json:"hive_id,omitempty"`
	Hive       *Hive      `gorm:"foreignKey:HiveID;constraint:OnDelete:CASCADE" json:"-"`
	Standalone bool       `gorm:"not null" json:"standalone"`

	Status string `gorm:"type:varchar(16);not null;index" json:"status"`
	Reboot string `gorm:"type:varchar(16);not null" json:"reboot"`
	// The schedule's budget as it was when the run started, so changing a window
	// mid-run does not change what the run in progress may do.
	MaintenanceBudget
	MaintenanceDrain
	// Error says why a run stopped, when it did not finish.
	Error string `gorm:"type:text;not null" json:"error,omitempty"`
	// StopRequested is an operator asking the run to stop after the node in
	// flight. Not an abort: a host halfway through a reboot is not something the
	// control plane can take back.
	StopRequested bool `gorm:"not null" json:"stop_requested"`

	WindowStart time.Time  `gorm:"type:timestamptz;not null" json:"window_start"`
	WindowEnd   time.Time  `gorm:"type:timestamptz;not null" json:"window_end"`
	StartedAt   time.Time  `gorm:"type:timestamptz;not null" json:"started_at"`
	FinishedAt  *time.Time `gorm:"type:timestamptz" json:"finished_at,omitempty"`

	Nodes []MaintenanceRunNode `gorm:"foreignKey:RunID;constraint:OnDelete:CASCADE" json:"nodes,omitempty"`
}

// A MaintenanceRunNode is one hypervisor's turn in a run.
type MaintenanceRunNode struct {
	ID    uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	RunID uuid.UUID `gorm:"type:uuid;not null;index" json:"run_id"`

	// No foreign key: the record of a node's turn outlives the machine record,
	// which a capacity sync may delete. Name is kept for the same reason.
	HypervisorID uuid.UUID `gorm:"type:uuid;not null;index" json:"hypervisor_id"`
	Name         string    `gorm:"type:varchar(255);not null" json:"name"`
	Position     int       `gorm:"not null" json:"position"`

	Status string `gorm:"type:varchar(16);not null" json:"status"`
	Reason string `gorm:"type:text;not null" json:"reason,omitempty"`

	TaskID *uuid.UUID `gorm:"type:uuid" json:"task_id,omitempty"`
	// Step is which part of the turn TaskID belongs to: MaintenanceStepAgent or
	// MaintenanceStepUpgrade. Empty on rows from before agents were upgraded
	// first, which only ever had the upgrade.
	//
	// default:'' is needed so the column can be added to a table that already
	// has rows. It is safe despite GORM dropping a zero value from an INSERT on a
	// field with a default: the default IS the zero value, so the stored value
	// cannot differ from the one the struct asked for.
	Step string `gorm:"type:varchar(16);not null;default:''" json:"step,omitempty"`
	// Migrations is every guest move made for this node's turn: out before the
	// upgrade, back after it. jsonb on the node rather than a table: it is read
	// only with the node, and its shape is the agent's task result.
	Migrations datatypes.JSONSlice[MaintenanceMigration] `gorm:"type:jsonb;not null;default:'[]'" json:"migrations,omitempty"`

	// CordonedAt is set when THIS RUN (or a failed run before it, whose cordon
	// this one inherited) cordoned the machine. A node it finds already cordoned
	// by somebody else is never uncordoned by it, and a node somebody cordons by
	// hand after this instant stays cordoned too.
	CordonedAt *time.Time `gorm:"type:timestamptz" json:"cordoned_at,omitempty"`
	// Restored is the cordon having been handed back.
	Restored bool `gorm:"not null" json:"restored"`

	StartedAt  *time.Time `gorm:"type:timestamptz" json:"started_at,omitempty"`
	Deadline   *time.Time `gorm:"type:timestamptz" json:"deadline,omitempty"`
	FinishedAt *time.Time `gorm:"type:timestamptz" json:"finished_at,omitempty"`
}

// Duration is the window's length.
func (s MaintenanceSchedule) Duration() time.Duration {
	return time.Duration(s.DurationMinutes) * time.Minute
}

// WindowAt returns the opening of the window that contains now, if any.
//
// A recurring window is looked for on today's date and yesterday's, in the
// schedule's own zone: a window may be up to twelve hours long, so one opened
// late yesterday can still be open. A zone that fails to load opens nothing —
// the schedule was validated when written, so that is a zone database that
// changed underneath it, and guessing UTC would reboot hosts at the wrong hour.
func (s MaintenanceSchedule) WindowAt(now time.Time) (time.Time, bool) {
	dur := s.Duration()
	switch s.Kind {
	case MaintenanceOnce:
		if s.OnceAt == nil {
			return time.Time{}, false
		}
		at := s.OnceAt.UTC()
		if !now.Before(at) && now.Before(at.Add(dur)) {
			return at, true
		}
		return time.Time{}, false
	case MaintenanceRecurring:
		loc, err := time.LoadLocation(s.Timezone)
		if err != nil {
			return time.Time{}, false
		}
		hh, mm, err := parseClock(s.StartTime)
		if err != nil {
			return time.Time{}, false
		}
		local := now.In(loc)
		for back := 0; back <= 1; back++ {
			day := local.AddDate(0, 0, -back)
			open := wallClock(day, hh, mm, loc)
			if s.Weekdays&(1<<int(open.Weekday())) == 0 {
				continue
			}
			if !now.Before(open) && now.Before(open.Add(dur)) {
				return open.UTC(), true
			}
		}
	}
	return time.Time{}, false
}

// NextOpenings returns up to n window openings strictly after now. Shown when a
// schedule is written, so a wrong zone or weekday is seen before it reboots
// anything.
func (s MaintenanceSchedule) NextOpenings(now time.Time, n int) []time.Time {
	var out []time.Time
	switch s.Kind {
	case MaintenanceOnce:
		if s.OnceAt != nil && s.OnceAt.After(now) {
			out = append(out, s.OnceAt.UTC())
		}
	case MaintenanceRecurring:
		loc, err := time.LoadLocation(s.Timezone)
		if err != nil {
			return nil
		}
		hh, mm, err := parseClock(s.StartTime)
		if err != nil {
			return nil
		}
		local := now.In(loc)
		for d := 0; d <= 7*n && len(out) < n; d++ {
			day := local.AddDate(0, 0, d)
			open := wallClock(day, hh, mm, loc)
			if s.Weekdays&(1<<int(open.Weekday())) == 0 || !open.After(now) {
				continue
			}
			out = append(out, open.UTC())
		}
	}
	return out
}

// Reasons a schedule is refused. Errors rather than refusal codes: these are
// malformed requests, not the fleet saying "not now".
var (
	ErrMaintenanceScope    = errors.New("name exactly one scope: a cluster, or the standalone pool")
	ErrMaintenanceName     = errors.New("a schedule needs a name of at most 100 characters")
	ErrMaintenanceKind     = errors.New("kind must be recurring or once")
	ErrMaintenanceDuration = fmt.Errorf("the window must be between %s and %s long",
		MaintenanceMinDuration, MaintenanceMaxDuration)
	ErrMaintenanceReboot   = errors.New("reboot must be if-needed, always or never")
	ErrMaintenanceTimezone = errors.New("unknown time zone; use an IANA name such as Europe/Helsinki")
	ErrMaintenanceClock    = errors.New("start_time must be HH:MM, 24-hour")
	ErrMaintenanceWeekdays = errors.New("a recurring window needs at least one weekday")
	ErrMaintenanceOnceAt   = errors.New("a one-off window needs once_at")
	ErrMaintenanceMaxNodes = fmt.Errorf("max_nodes_per_run must be between 0 (all) and %d",
		MaintenanceMaxNodesPerRun)
	ErrMaintenancePct = fmt.Errorf("maintenance_pct must be between 0 and %d", MaintenanceMaxPct)

	ErrMaintenanceDrainMode       = errors.New("drain_mode must be empty (off), return-home or one-way")
	ErrMaintenanceDrainStandalone = errors.New("guests can only be moved within a cluster; a standalone window cannot drain")
	ErrMaintenanceDrainBwlimit    = errors.New("drain_bwlimit_mib must be between 0 (no limit) and 100000")
	ErrMaintenanceDrainNetwork    = errors.New("migration_network must be a CIDR such as 10.212.0.0/24")
)

// ValidateMaintenanceSchedule returns the first thing wrong with a schedule.
func ValidateMaintenanceSchedule(s MaintenanceSchedule) error {
	if (s.HiveID == nil) != s.Standalone {
		return ErrMaintenanceScope
	}
	if name := strings.TrimSpace(s.Name); name == "" || len(name) > 100 {
		return ErrMaintenanceName
	}
	d := s.Duration()
	if d < MaintenanceMinDuration || d > MaintenanceMaxDuration {
		return ErrMaintenanceDuration
	}
	switch s.Reboot {
	case RebootIfNeeded, RebootAlways, RebootNever:
	default:
		return ErrMaintenanceReboot
	}
	if s.MaxNodesPerRun < 0 || s.MaxNodesPerRun > MaintenanceMaxNodesPerRun {
		return ErrMaintenanceMaxNodes
	}
	if s.MaintenancePct < 0 || s.MaintenancePct > MaintenanceMaxPct {
		return ErrMaintenancePct
	}
	if err := validateDrain(s.MaintenanceDrain, s.Standalone); err != nil {
		return err
	}
	switch s.Kind {
	case MaintenanceRecurring:
		if s.Weekdays&0x7f == 0 || s.Weekdays&^0x7f != 0 {
			return ErrMaintenanceWeekdays
		}
		if _, _, err := parseClock(s.StartTime); err != nil {
			return ErrMaintenanceClock
		}
		// An empty name loads as UTC, which is a silent default; refused so the
		// zone is always one somebody chose.
		if s.Timezone == "" {
			return ErrMaintenanceTimezone
		}
		if _, err := time.LoadLocation(s.Timezone); err != nil {
			return ErrMaintenanceTimezone
		}
	case MaintenanceOnce:
		if s.OnceAt == nil {
			return ErrMaintenanceOnceAt
		}
	default:
		return ErrMaintenanceKind
	}
	return nil
}

func parseClock(s string) (int, int, error) {
	t, err := time.Parse("15:04", s)
	if err != nil || len(s) != 5 {
		return 0, 0, ErrMaintenanceClock
	}
	return t.Hour(), t.Minute(), nil
}

// wallClock is hh:mm on day's date in loc, with a wall time that does not exist
// moved FORWARD.
//
// On a spring-forward date the hour the clocks skip has no instant, and
// time.Date resolves it with the offset from AFTER the gap, landing an hour
// BEFORE it: 02:00 in New York on its change date came back as 01:00 EST, so the
// window opened before anybody's clock reached its start. Moving the missing time
// on by the length of the gap gives 03:00 EDT, which is what every clock in that
// zone reads once the window could have started. An ambiguous fall-back time
// keeps time.Date's answer, the first of the two.
func wallClock(day time.Time, hh, mm int, loc *time.Location) time.Time {
	t := time.Date(day.Year(), day.Month(), day.Day(), hh, mm, 0, 0, loc)
	// Compared as naive wall clocks, so a gap at midnight that lands on the
	// previous date is caught too.
	want := time.Date(day.Year(), day.Month(), day.Day(), hh, mm, 0, 0, time.UTC)
	got := time.Date(t.Year(), t.Month(), t.Day(), t.Hour(), t.Minute(), 0, 0, time.UTC)
	if got.Before(want) {
		t = t.Add(want.Sub(got))
	}
	return t
}

// MaintenanceRunIsTerminal is the single definition of a finished run.
func MaintenanceRunIsTerminal(status string) bool {
	return status != MaintenanceRunRunning
}

func validateDrain(d MaintenanceDrain, standalone bool) error {
	switch d.DrainMode {
	case DrainOff, DrainReturnHome, DrainOneWay:
	default:
		return ErrMaintenanceDrainMode
	}
	if d.DrainMode != DrainOff && standalone {
		return ErrMaintenanceDrainStandalone
	}
	if d.DrainBwlimitMiB < 0 || d.DrainBwlimitMiB > 100000 {
		return ErrMaintenanceDrainBwlimit
	}
	if d.MigrationNetwork != "" {
		if _, err := netip.ParsePrefix(d.MigrationNetwork); err != nil {
			return ErrMaintenanceDrainNetwork
		}
	}
	return nil
}
