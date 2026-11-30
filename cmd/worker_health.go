package cmd

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net"
	"net/http"
	"sync/atomic"
	"time"
)

// workerHealth is the worker's answer to the image's HEALTHCHECK.
//
// The worker served no HTTP, so the one HEALTHCHECK in the image (wget
// 127.0.0.1:8080/healthz) failed for it and every worker container read as
// unhealthy; the deploy needed a per-service override to `pidof apiary`. The
// same paths as the api now mean the same things:
//
//   - /healthz is liveness: the process is up and has not begun shutting down.
//     It does not touch the database, so a Postgres restart does not make an
//     orchestrator kill a worker that would have reconnected on its own — and it
//     answers during a long MIGRATE_ON_START rather than failing it.
//   - /readyz is readiness: River has started and the control database answers.
type workerHealth struct {
	started  atomic.Bool
	stopping atomic.Bool
	ping     func(context.Context) error
}

func (h *workerHealth) handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) {
		if h.stopping.Load() {
			writeHealth(w, http.StatusServiceUnavailable, "stopping")
			return
		}
		status := "starting"
		if h.started.Load() {
			status = "ok"
		}
		writeHealth(w, http.StatusOK, status)
	})
	mux.HandleFunc("GET /readyz", func(w http.ResponseWriter, r *http.Request) {
		if !h.started.Load() || h.stopping.Load() {
			writeHealth(w, http.StatusServiceUnavailable, "unavailable")
			return
		}
		ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
		defer cancel()
		if h.ping != nil {
			if err := h.ping(ctx); err != nil {
				slog.ErrorContext(r.Context(), "worker readiness probe failed", "error", err)
				writeHealth(w, http.StatusServiceUnavailable, "unavailable")
				return
			}
		}
		writeHealth(w, http.StatusOK, "ok")
	})
	return mux
}

func writeHealth(w http.ResponseWriter, code int, status string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(map[string]string{"status": status})
}

// serveWorkerHealth listens on loopback only: the probe is for the container's
// own HEALTHCHECK, and the worker has nothing to offer anyone else. A port that
// cannot be bound is a warning, not a failure — a worker that works its queue
// with no health endpoint is better than one that refuses to start.
func serveWorkerHealth(port string, h *workerHealth) (shutdown func()) {
	ln, err := net.Listen("tcp", net.JoinHostPort("127.0.0.1", port))
	if err != nil {
		slog.Warn("worker health endpoint not started; the image HEALTHCHECK will fail for this "+
			"container", "port", port, "error", err)
		return func() {}
	}
	srv := &http.Server{Handler: h.handler(), ReadHeaderTimeout: 5 * time.Second}
	go func() {
		if err := srv.Serve(ln); err != nil && !errors.Is(err, http.ErrServerClosed) {
			slog.Warn("worker health endpoint stopped", "error", err)
		}
	}()
	return func() {
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()
		_ = srv.Shutdown(ctx)
	}
}
