package bee

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
)

// heartbeatServer fails the first `failFirst` heartbeats with 503 and records
// whether each one carried back=true.
func heartbeatServer(t *testing.T, failFirst int) (*httptest.Server, func() []bool) {
	t.Helper()
	var mu sync.Mutex
	var backs []bool
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/v1/agent/heartbeat" {
			http.NotFound(w, r)
			return
		}
		raw, _ := io.ReadAll(r.Body)
		var body map[string]any
		_ = json.Unmarshal(raw, &body)
		mu.Lock()
		backs = append(backs, body["back"] == true)
		n := len(backs)
		mu.Unlock()
		if n <= failFirst {
			http.Error(w, `{"status":503}`, http.StatusServiceUnavailable)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{}`))
	}))
	t.Cleanup(srv.Close)
	return srv, func() []bool { mu.Lock(); defer mu.Unlock(); return append([]bool(nil), backs...) }
}

func testBee(t *testing.T, url string) *Bee {
	t.Helper()
	client, err := NewClient(url, "pub", "secret")
	if err != nil {
		t.Fatal(err)
	}
	return New(Options{Client: client}, nil)
}

// The start-up "back" report is sent when the network is least likely to work
// (on a Proxmox host network-online.target does not mean DNS answers). A failed
// first attempt must ride on the next heartbeat, not be dropped — otherwise the
// host stays "expectedly absent" until its declaration runs out.
func TestAFailedBackReportIsRetriedOnTheNextHeartbeat(t *testing.T) {
	srv, seen := heartbeatServer(t, 1)
	b := testBee(t, srv.URL)
	ctx := context.Background()

	if err := b.Back(ctx); err == nil {
		t.Fatal("the first heartbeat was meant to fail")
	}
	if _, err := b.heartbeat(ctx, heartbeatOpts{}); err != nil {
		t.Fatalf("second heartbeat: %v", err)
	}
	if _, err := b.heartbeat(ctx, heartbeatOpts{}); err != nil {
		t.Fatalf("third heartbeat: %v", err)
	}

	got := seen()
	want := []bool{true, true, false}
	if len(got) != len(want) {
		t.Fatalf("heartbeats %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("back flags %v, want %v: retried until accepted, then never again", got, want)
		}
	}
}

// A new declaration supersedes a "back" still owed: a host announcing another
// reboot is not back.
func TestADeclarationWinsOverAPendingBack(t *testing.T) {
	srv, seen := heartbeatServer(t, 1)
	b := testBee(t, srv.URL)
	ctx := context.Background()

	_ = b.Back(ctx) // fails; back now pending
	if _, err := b.heartbeat(ctx, heartbeatOpts{unavailableFor: 900e9, unavailableReason: "rebooting"}); err != nil {
		t.Fatalf("declaration: %v", err)
	}
	if _, err := b.heartbeat(ctx, heartbeatOpts{}); err != nil {
		t.Fatal(err)
	}
	if got := seen(); len(got) != 3 || got[1] || got[2] {
		t.Fatalf("back flags %v: the declaration must not carry back, and nothing after it may", got)
	}
}
