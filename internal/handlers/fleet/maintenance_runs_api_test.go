package fleet

import (
	"encoding/json"
	"net/http"
	"testing"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"github.com/glueops/apiary/internal/models/tenant"
)

type runsPage struct {
	Runs       []MaintenanceRunView `json:"runs"`
	NextBefore string               `json:"next_before"`
}

// seedRun writes a finished run of the given status, started `ago` before now,
// with one node per status in nodeStatuses.
func seedRun(t *testing.T, db *gorm.DB, hive *tenant.Hive, sched *tenant.MaintenanceSchedule,
	status string, ago time.Duration, nodeStatuses ...string) tenant.MaintenanceRun {
	t.Helper()
	at := time.Now().UTC().Add(-ago).Truncate(time.Second)
	run := tenant.MaintenanceRun{Status: status, Reboot: tenant.RebootAlways,
		WindowStart: at, WindowEnd: at.Add(time.Hour), StartedAt: at, FinishedAt: &at}
	if hive != nil {
		run.HiveID = &hive.ID
	} else {
		run.Standalone = true
	}
	if sched != nil {
		run.ScheduleID = &sched.ID
	}
	if err := db.Create(&run).Error; err != nil {
		t.Fatal(err)
	}
	for i, st := range nodeStatuses {
		name := "hv" + string(rune('1'+i))
		hv := tenant.Hypervisor{Name: &name, Address: "192.0.2." + string(rune('1'+i))}
		if err := db.Create(&hv).Error; err != nil {
			t.Fatal(err)
		}
		node := tenant.MaintenanceRunNode{RunID: run.ID, HypervisorID: hv.ID, Name: name,
			Position: i, Status: st, StartedAt: &at, FinishedAt: &at}
		if err := db.Create(&node).Error; err != nil {
			t.Fatal(err)
		}
	}
	return run
}

func TestMaintenanceRunsListFiltersCountsTriggersAndPages(t *testing.T) {
	api, db, _ := ackAPI(t)
	hive := tenant.Hive{Name: "dc1"}
	if err := db.Create(&hive).Error; err != nil {
		t.Fatal(err)
	}
	weekly := tenant.MaintenanceSchedule{HiveID: &hive.ID, Name: "weekly", Kind: tenant.MaintenanceRecurring,
		Weekdays: 1, StartTime: "02:00", Timezone: "UTC", DurationMinutes: 60, Reboot: tenant.RebootAlways}
	once := tenant.MaintenanceSchedule{HiveID: &hive.ID, Name: "Run now", Kind: tenant.MaintenanceOnce,
		DurationMinutes: 60, Reboot: tenant.RebootAlways}
	for _, s := range []*tenant.MaintenanceSchedule{&weekly, &once} {
		if err := db.Create(s).Error; err != nil {
			t.Fatal(err)
		}
	}
	newest := seedRun(t, db, &hive, &once, tenant.MaintenanceRunSucceeded, 1*time.Hour,
		tenant.MaintenanceNodeSucceeded, tenant.MaintenanceNodeSkipped)
	middle := seedRun(t, db, &hive, &weekly, tenant.MaintenanceRunFailed, 2*time.Hour,
		tenant.MaintenanceNodeFailed, tenant.MaintenanceNodeSkipped, tenant.MaintenanceNodeSkipped)
	oldest := seedRun(t, db, &hive, &weekly, tenant.MaintenanceRunSucceeded, 3*time.Hour,
		tenant.MaintenanceNodeSucceeded)
	seedRun(t, db, nil, nil, tenant.MaintenanceRunSucceeded, 30*time.Minute, tenant.MaintenanceNodeSucceeded)

	decode := func(path string) runsPage {
		t.Helper()
		resp := api.Get(path)
		if resp.Code != http.StatusOK {
			t.Fatalf("GET %s: %d %s", path, resp.Code, resp.Body.String())
		}
		var p runsPage
		if err := json.Unmarshal(resp.Body.Bytes(), &p); err != nil {
			t.Fatal(err)
		}
		return p
	}

	// Cluster filter, summary, page of two.
	p := decode("/fleet/maintenance/runs?hive_id=" + hive.ID.String() + "&summary=true&limit=2")
	if len(p.Runs) != 2 || p.Runs[0].ID != newest.ID.String() || p.Runs[1].ID != middle.ID.String() {
		t.Fatalf("first page = %+v", ids(p.Runs))
	}
	if p.NextBefore == "" {
		t.Fatal("no next_before although an older run exists")
	}
	r := p.Runs[0]
	if r.Trigger != "one-off" || r.HiveName != "dc1" || r.ScheduleName != "Run now" {
		t.Fatalf("newest: trigger %q hive %q schedule %q", r.Trigger, r.HiveName, r.ScheduleName)
	}
	if len(r.Nodes) != 0 {
		t.Fatal("summary carried the nodes")
	}
	if c := p.Runs[1].Counts; c.Total != 3 || c.Failed != 1 || c.Skipped != 2 || c.Upgraded != 0 {
		t.Fatalf("middle counts = %+v", c)
	}
	if p.Runs[1].Trigger != "scheduled" {
		t.Fatalf("middle trigger %q, want scheduled", p.Runs[1].Trigger)
	}

	// Page back.
	p2 := decode("/fleet/maintenance/runs?hive_id=" + hive.ID.String() + "&summary=true&limit=2&before=" + p.NextBefore)
	if len(p2.Runs) != 1 || p2.Runs[0].ID != oldest.ID.String() || p2.NextBefore != "" {
		t.Fatalf("second page = %v next=%q", ids(p2.Runs), p2.NextBefore)
	}

	// Status filter.
	failed := decode("/fleet/maintenance/runs?status=failed")
	if len(failed.Runs) != 1 || failed.Runs[0].ID != middle.ID.String() {
		t.Fatalf("status=failed = %v", ids(failed.Runs))
	}

	// Standalone filter.
	alone := decode("/fleet/maintenance/runs?standalone=true")
	if len(alone.Runs) != 1 || !alone.Runs[0].Standalone {
		t.Fatalf("standalone = %v", ids(alone.Runs))
	}
}

func TestMaintenanceRunsGetOne(t *testing.T) {
	api, db, _ := ackAPI(t)
	run := seedRun(t, db, nil, nil, tenant.MaintenanceRunFailed, time.Hour,
		tenant.MaintenanceNodeSucceeded, tenant.MaintenanceNodeFailed)

	resp := api.Get("/fleet/maintenance/runs/" + run.ID.String())
	if resp.Code != http.StatusOK {
		t.Fatalf("%d %s", resp.Code, resp.Body.String())
	}
	var v MaintenanceRunView
	if err := json.Unmarshal(resp.Body.Bytes(), &v); err != nil {
		t.Fatal(err)
	}
	if v.ID != run.ID.String() || len(v.Nodes) != 2 || v.Counts.Upgraded != 1 || v.Counts.Failed != 1 {
		t.Fatalf("got %+v", v)
	}
	if resp := api.Get("/fleet/maintenance/runs/" + uuid.New().String()); resp.Code != http.StatusNotFound {
		t.Fatalf("unknown run: %d, want 404", resp.Code)
	}
}

func ids(runs []MaintenanceRunView) []string {
	out := make([]string, len(runs))
	for i, r := range runs {
		out[i] = r.ID
	}
	return out
}
