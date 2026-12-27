package fleet

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"

	"github.com/glueops/apiary/internal/models/tenant"
)

func TestMaintenanceWindowDrainSettings(t *testing.T) {
	api, db, _ := ackAPI(t)
	dc1, dc2 := tenant.Hive{Name: "dc1"}, tenant.Hive{Name: "dc2"}
	for _, h := range []*tenant.Hive{&dc1, &dc2} {
		if err := db.Create(h).Error; err != nil {
			t.Fatal(err)
		}
	}
	mk := func(name string, hive *tenant.Hive) tenant.Hypervisor {
		hv := tenant.Hypervisor{Name: &name, Address: name + ".test", HiveID: &hive.ID}
		if err := db.Create(&hv).Error; err != nil {
			t.Fatal(err)
		}
		return hv
	}
	inDC1, inDC2 := mk("hv1", &dc1), mk("hv9", &dc2)

	body := func(hive, extra string) map[string]any {
		var m map[string]any
		_ = json.Unmarshal([]byte(`{"name":"w","kind":"recurring","weekdays":[0],"start_time":"02:00",
			"timezone":"UTC","duration_minutes":120,"reboot":"if-needed","enabled":true`+hive+extra+`}`), &m)
		return m
	}
	hiveField := `,"hive_id":"` + dc1.ID.String() + `"`

	// Valid: saved and echoed back.
	resp := api.Post("/fleet/maintenance/schedules", body(hiveField,
		`,"drain_mode":"return-home","drain_targets":["`+inDC1.ID.String()+`"],"drain_bwlimit_mib":200,"migration_network":"10.212.0.0/24"`))
	if resp.Code != http.StatusCreated && resp.Code != http.StatusOK {
		t.Fatalf("create: %d %s", resp.Code, resp.Body.String())
	}
	var v MaintenanceScheduleView
	_ = json.Unmarshal(resp.Body.Bytes(), &v)
	if v.DrainMode != "return-home" || len(v.DrainTargets) != 1 || v.DrainTargets[0] != inDC1.ID.String() ||
		v.DrainBwlimit != 200 || v.MigrationNet != "10.212.0.0/24" {
		t.Fatalf("view = %+v", v)
	}

	// A target in another cluster is refused now, not at run time.
	resp = api.Post("/fleet/maintenance/schedules", body(hiveField,
		`,"drain_mode":"one-way","drain_targets":["`+inDC2.ID.String()+`"]`))
	if resp.Code != http.StatusUnprocessableEntity || !strings.Contains(resp.Body.String(), "this window's cluster") {
		t.Fatalf("foreign target: %d %s", resp.Code, resp.Body.String())
	}

	// A standalone window cannot drain.
	resp = api.Post("/fleet/maintenance/schedules", body(`,"standalone":true`, `,"drain_mode":"return-home"`))
	if resp.Code == http.StatusCreated || resp.Code == http.StatusOK {
		t.Fatal("a standalone window was allowed to drain")
	}

	// An edit keeps the drain fields: the update names its columns.
	upd := body("", `,"drain_mode":"one-way","drain_bwlimit_mib":50`)
	resp = api.Put("/fleet/maintenance/schedules/"+v.ID, upd)
	if resp.Code != http.StatusOK {
		t.Fatalf("update: %d %s", resp.Code, resp.Body.String())
	}
	var s tenant.MaintenanceSchedule
	if err := db.First(&s, "id = ?", v.ID).Error; err != nil {
		t.Fatal(err)
	}
	if s.DrainMode != tenant.DrainOneWay || s.DrainBwlimitMiB != 50 {
		t.Fatalf("stored after edit: mode %q bwlimit %d", s.DrainMode, s.DrainBwlimitMiB)
	}
}
