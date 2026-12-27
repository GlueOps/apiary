package bee

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"sync"
	"testing"

	"github.com/glueops/apiary-agent/internal/store"
)

// An executor's result is recorded through Env.SetResult and goes out with the
// terminal report — the control plane acts on it (which guest moved where).
func TestATaskResultIsSentWithItsTerminalReport(t *testing.T) {
	ctx := context.Background()
	var mu sync.Mutex
	var sent map[string]any
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/v1/agent/tasks/t-res/status" {
			http.NotFound(w, r)
			return
		}
		raw, _ := io.ReadAll(r.Body)
		mu.Lock()
		_ = json.Unmarshal(raw, &sent)
		mu.Unlock()
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"status":"succeeded"}`))
	}))
	t.Cleanup(srv.Close)

	st, err := store.Open(ctx, filepath.Join(t.TempDir(), "state.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })
	task := store.Task{ID: "t-res", Kind: "fleet.host.migrate-guests", Attempt: 1}
	if err := st.AcceptTask(ctx, task); err != nil {
		t.Fatal(err)
	}
	client, err := NewClient(srv.URL, "pub", "secret")
	if err != nil {
		t.Fatal(err)
	}
	b := New(Options{Client: client, Store: st}, map[string]Executor{
		task.Kind: func(_ context.Context, _ store.Task, e *Env) error {
			e.SetResult(map[string]any{"moves": []map[string]string{
				{"vmid": "101", "to": "hv02", "status": "moved"},
			}})
			return nil
		},
	})

	b.execute(ctx, task)
	if err := b.reportTerminal(ctx); err != nil {
		t.Fatalf("report: %v", err)
	}

	mu.Lock()
	defer mu.Unlock()
	if sent == nil {
		t.Fatal("no report was sent")
	}
	result, ok := sent["result"].(map[string]any)
	if !ok {
		t.Fatalf("the report carried no result: %v", sent)
	}
	moves, _ := result["moves"].([]any)
	if len(moves) != 1 || moves[0].(map[string]any)["to"] != "hv02" {
		t.Fatalf("result = %v", result)
	}
	if sent["status"] != "succeeded" {
		t.Fatalf("status = %v", sent["status"])
	}
}

// A task with no result reports without one: the field is absent, not empty.
func TestAReportWithoutAResultOmitsIt(t *testing.T) {
	if r := resultForReport(""); r != nil {
		t.Fatalf("empty stored result became %v", r)
	}
	if r := resultForReport("not json"); r != nil {
		t.Fatalf("an unreadable result became %v", r)
	}
}
