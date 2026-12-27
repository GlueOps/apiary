package cmd

import (
	"context"
	"errors"
	"net"
	"net/http"
	"net/http/httptest"
	"testing"
)

func probe(t *testing.T, h *workerHealth, path string) int {
	t.Helper()
	rec := httptest.NewRecorder()
	h.handler().ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
	return rec.Code
}

func TestWorkerHealthTracksTheLifecycle(t *testing.T) {
	var dbDown bool
	h := &workerHealth{ping: func(context.Context) error {
		if dbDown {
			return errors.New("connection refused")
		}
		return nil
	}}

	// Starting (migrating, waiting on the database): alive, not ready.
	if got := probe(t, h, "/healthz"); got != http.StatusOK {
		t.Fatalf("starting: /healthz = %d, want 200 — a slow migration would read as a dead worker", got)
	}
	if got := probe(t, h, "/readyz"); got != http.StatusServiceUnavailable {
		t.Fatalf("starting: /readyz = %d, want 503", got)
	}

	h.started.Store(true)
	if probe(t, h, "/healthz") != http.StatusOK || probe(t, h, "/readyz") != http.StatusOK {
		t.Fatal("running: want both 200")
	}

	// Database down: not ready, but still alive — liveness must not restart a
	// worker that will reconnect by itself.
	dbDown = true
	if got := probe(t, h, "/readyz"); got != http.StatusServiceUnavailable {
		t.Fatalf("db down: /readyz = %d, want 503", got)
	}
	if got := probe(t, h, "/healthz"); got != http.StatusOK {
		t.Fatalf("db down: /healthz = %d, want 200", got)
	}

	h.stopping.Store(true)
	if got := probe(t, h, "/healthz"); got != http.StatusServiceUnavailable {
		t.Fatalf("stopping: /healthz = %d, want 503", got)
	}
}

// The image HEALTHCHECK is `wget http://127.0.0.1:8080/healthz`; the worker has
// to actually be listening there.
func TestServeWorkerHealthListensOnLoopback(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	_, port, _ := net.SplitHostPort(ln.Addr().String())
	_ = ln.Close()

	stop := serveWorkerHealth(port, &workerHealth{})
	defer stop()
	resp, err := http.Get("http://127.0.0.1:" + port + "/healthz")
	if err != nil {
		t.Fatal(err)
	}
	_ = resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("GET /healthz = %d", resp.StatusCode)
	}
}

func TestServeWorkerHealthDoesNotFailWhenThePortIsTaken(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = ln.Close() }()
	_, port, _ := net.SplitHostPort(ln.Addr().String())
	serveWorkerHealth(port, &workerHealth{})() // must not panic or exit
}
