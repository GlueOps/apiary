package fleet

import (
	"encoding/json"
	"net/http"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/glueops/apiary/internal/models/tenant"
)

func TestMaintenanceHoldAndRelease(t *testing.T) {
	api, db, p := ackAPI(t)
	name := "hv1"
	hv := tenant.Hypervisor{Name: &name, Address: "192.0.2.1"}
	if err := db.Create(&hv).Error; err != nil {
		t.Fatal(err)
	}
	path := "/fleet/hypervisors/" + hv.ID.String() + "/maintenance/hold"

	// Placing a hold records when, why and who, and audits it.
	resp := api.Put(path, map[string]any{"reason": "  carries the edge firewalls "})
	if resp.Code != http.StatusOK {
		t.Fatalf("hold: %d %s", resp.Code, resp.Body.String())
	}
	var body struct {
		HeldAt string `json:"held_at"`
		Reason string `json:"reason"`
	}
	if err := json.Unmarshal(resp.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	if body.HeldAt == "" || body.Reason != "carries the edge firewalls" {
		t.Fatalf("response %+v", body)
	}
	var got tenant.Hypervisor
	db.First(&got, "id = ?", hv.ID)
	if got.MaintenanceHoldAt == nil || got.MaintenanceHoldReason != "carries the edge firewalls" ||
		got.MaintenanceHoldByID == nil || *got.MaintenanceHoldByID != *p.UserID {
		t.Fatalf("stored %+v", got)
	}
	first := *got.MaintenanceHoldAt

	// Changing the reason keeps "held since".
	time.Sleep(10 * time.Millisecond)
	if resp = api.Put(path, map[string]any{"reason": "firewalls and DNS"}); resp.Code != http.StatusOK {
		t.Fatalf("re-hold: %d", resp.Code)
	}
	db.First(&got, "id = ?", hv.ID)
	if !got.MaintenanceHoldAt.Equal(first) || got.MaintenanceHoldReason != "firewalls and DNS" {
		t.Fatalf("re-hold moved the time or kept the old reason: %v %q", got.MaintenanceHoldAt,
			got.MaintenanceHoldReason)
	}

	// A blank reason is refused: it is what every skipped run shows.
	if resp = api.Put(path, map[string]any{"reason": "   "}); resp.Code != http.StatusUnprocessableEntity {
		t.Fatalf("blank reason: %d", resp.Code)
	}

	// Release clears all three, and a second release is a conflict.
	if resp = api.Delete(path); resp.Code != http.StatusOK {
		t.Fatalf("release: %d %s", resp.Code, resp.Body.String())
	}
	got = tenant.Hypervisor{}
	db.First(&got, "id = ?", hv.ID)
	if got.MaintenanceHoldAt != nil || got.MaintenanceHoldReason != "" || got.MaintenanceHoldByID != nil {
		t.Fatalf("release left %+v", got)
	}
	if resp = api.Delete(path); resp.Code != http.StatusConflict {
		t.Fatalf("second release: %d", resp.Code)
	}

	var actions []string
	db.Model(&tenant.AuditEvent{}).Order("created_at").Pluck("action", &actions)
	want := []string{tenant.AuditMaintenanceHold, tenant.AuditMaintenanceHold, tenant.AuditMaintenanceRelease}
	if len(actions) != len(want) {
		t.Fatalf("audit %v, want %v", actions, want)
	}
	for i := range want {
		if actions[i] != want[i] {
			t.Fatalf("audit %v, want %v", actions, want)
		}
	}
}

func TestMaintenanceHoldUnknownHost(t *testing.T) {
	api, _, _ := ackAPI(t)
	path := "/fleet/hypervisors/" + uuid.NewString() + "/maintenance/hold"
	if resp := api.Put(path, map[string]any{"reason": "x"}); resp.Code != http.StatusNotFound {
		t.Fatalf("hold: %d", resp.Code)
	}
	if resp := api.Delete(path); resp.Code != http.StatusNotFound {
		t.Fatalf("release: %d", resp.Code)
	}
}
