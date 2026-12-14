package bee

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"

	"github.com/glueops/apiary-agent/internal/kea"
)

// fakeDHCPHost is Kea, recorded.
type fakeDHCPHost struct {
	mu      sync.Mutex
	applied []string
	stops   int
	result  kea.Result
	leases  []kea.Lease
}

func (f *fakeDHCPHost) Apply(_ context.Context, _ kea.Desired, digest string) kea.Result {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.applied = append(f.applied, digest)
	if f.result.Status == "" {
		return kea.Result{Status: kea.StatusOK}
	}
	return f.result
}

func (f *fakeDHCPHost) Stop(context.Context) error { f.mu.Lock(); f.stops++; f.mu.Unlock(); return nil }

func (f *fakeDHCPHost) Leases(context.Context) ([]kea.Lease, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]kea.Lease(nil), f.leases...), nil
}

// dhcpServer is the control plane's two DHCP endpoints, counting calls.
type dhcpServer struct {
	mu      sync.Mutex
	role    string
	digest  string
	fetches int
	posts   [][]map[string]any
}

func (s *dhcpServer) handler(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	defer s.mu.Unlock()
	w.Header().Set("Content-Type", "application/json")
	switch r.URL.Path {
	case "/api/v1/agent/dhcp":
		s.fetches++
		body := map[string]any{"role": s.role}
		if s.role == "primary" {
			body["digest"] = s.digest
			body["desired"] = map[string]any{
				"network_id": "11111111-1111-1111-1111-111111111111", "bridge": "vmbr0",
				"subnets": []any{map[string]any{
					"id": 1, "cidr": "198.51.100.0/24", "dns_servers": []string{}, "lease_seconds": 3600,
					"renew_seconds": 900, "rebind_seconds": 1800, "pools": []any{}, "reservations": []any{},
				}},
			}
		}
		_ = json.NewEncoder(w).Encode(body)
	case "/api/v1/agent/dhcp/leases":
		raw, _ := io.ReadAll(r.Body)
		var body struct {
			Leases []map[string]any `json:"leases"`
		}
		_ = json.Unmarshal(raw, &body)
		s.posts = append(s.posts, body.Leases)
		_, _ = w.Write([]byte(`{"kept": 1, "dropped": 0}`))
	default:
		http.NotFound(w, r)
	}
}

func dhcpBee(t *testing.T, role, digest string) (*Bee, *fakeDHCPHost, *dhcpServer) {
	t.Helper()
	s := &dhcpServer{role: role, digest: digest}
	srv := httptest.NewServer(http.HandlerFunc(s.handler))
	t.Cleanup(srv.Close)
	client, err := NewClient(srv.URL, "pub", "secret")
	if err != nil {
		t.Fatal(err)
	}
	host := &fakeDHCPHost{}
	return New(Options{Client: client, DHCP: host}, nil), host, s
}

// A6: no instruction is HOLD. Nothing is fetched, applied or stopped.
func TestDHCPHoldDoesNothing(t *testing.T) {
	b, host, s := dhcpBee(t, "primary", "sha256:a")
	b.convergeDHCP(t.Context(), nil, time.Now())
	if s.fetches != 0 || len(host.applied) != 0 || host.stops != 0 {
		t.Fatalf("hold acted: fetches %d applied %v stops %d", s.fetches, host.applied, host.stops)
	}
}

func TestDHCPPrimaryAppliesOnceAndReportsIt(t *testing.T) {
	b, host, s := dhcpBee(t, "primary", "sha256:a")
	host.leases = []kea.Lease{{IP: "198.51.100.100", MAC: "bc:24:11:aa:bb:cc", State: "assigned",
		ClientID: "01:bc:24:11:aa:bb:cc", Hostname: "web01", ExpiresAt: time.Unix(1797120700, 0)}}
	d := &desiredDHCP{role: "primary", digest: "sha256:a"}
	now := time.Now()

	b.convergeDHCP(t.Context(), d, now)
	if len(host.applied) != 1 || host.applied[0] != "sha256:a" {
		t.Fatalf("applied %v", host.applied)
	}
	if digest, status, _ := b.dhcp.report(); digest != "sha256:a" || status != kea.StatusOK {
		t.Fatalf("report = %q %q", digest, status)
	}
	if len(s.posts) != 1 || s.posts[0][0]["ip"] != "198.51.100.100" || s.posts[0][0]["client_id"] != "01:bc:24:11:aa:bb:cc" {
		t.Fatalf("lease posts = %+v", s.posts)
	}

	// Nothing changed: nothing is fetched, applied or sent.
	b.convergeDHCP(t.Context(), d, now.Add(time.Minute))
	if s.fetches != 1 || len(host.applied) != 1 || len(s.posts) != 1 {
		t.Fatalf("an unchanged state acted: fetches %d applied %v posts %d", s.fetches, host.applied, len(s.posts))
	}
	// The same leases are re-sent once the last report is getting old.
	b.convergeDHCP(t.Context(), d, now.Add(6*time.Minute))
	if len(s.posts) != 2 {
		t.Fatalf("posts = %d after the resend interval", len(s.posts))
	}
	// A new digest is applied.
	s.digest = "sha256:b"
	b.convergeDHCP(t.Context(), &desiredDHCP{role: "primary", digest: "sha256:b"}, now.Add(7*time.Minute))
	if len(host.applied) != 2 || host.applied[1] != "sha256:b" {
		t.Fatalf("applied %v", host.applied)
	}
}

// A7: a failed apply leaves the old digest reported, and is not retried in a
// tight loop.
func TestDHCPFailureIsReportedAndBackedOff(t *testing.T) {
	b, host, s := dhcpBee(t, "primary", "sha256:a")
	host.result = kea.Result{Status: kea.StatusInvalidConfig, Detail: "kea-dhcp4 -t refused the config"}
	d := &desiredDHCP{role: "primary", digest: "sha256:a"}
	now := time.Now()

	b.convergeDHCP(t.Context(), d, now)
	if digest, status, detail := b.dhcp.report(); digest != "" || status != kea.StatusInvalidConfig || detail == "" {
		t.Fatalf("report = %q %q %q", digest, status, detail)
	}
	b.convergeDHCP(t.Context(), d, now.Add(time.Minute))
	if s.fetches != 1 {
		t.Fatalf("retried within the back-off: %d fetches", s.fetches)
	}
	if len(s.posts) != 0 {
		t.Fatal("leases were reported from a Kea that is not serving the desired state")
	}
	b.convergeDHCP(t.Context(), d, now.Add(6*time.Minute))
	if s.fetches != 2 {
		t.Fatalf("not retried after the back-off: %d fetches", s.fetches)
	}
}

// A9: a standby does not run Kea and says why; a host that stops serving
// stops Kea once, not on every heartbeat.
func TestDHCPStandbyAndNoneStopKeaOnce(t *testing.T) {
	b, host, s := dhcpBee(t, "standby", "")
	b.convergeDHCP(t.Context(), &desiredDHCP{role: "standby"}, time.Now())
	if host.stops != 1 || len(host.applied) != 0 || s.fetches != 0 {
		t.Fatalf("standby: stops %d applied %v fetches %d", host.stops, host.applied, s.fetches)
	}
	if _, status, _ := b.dhcp.report(); status != kea.StatusStandbyUnsupported {
		t.Fatalf("standby status = %q", status)
	}
	b.convergeDHCP(t.Context(), &desiredDHCP{role: "standby"}, time.Now())
	if host.stops != 1 {
		t.Fatal("stopped again on an unchanged role")
	}

	b.convergeDHCP(t.Context(), &desiredDHCP{role: "none"}, time.Now())
	if host.stops != 2 {
		t.Fatal("none did not stop Kea")
	}
	if digest, status, _ := b.dhcp.report(); digest != "" || status != "" {
		t.Fatalf("a host serving nothing reports %q %q", digest, status)
	}
}

// The assignment can move between the heartbeat and the fetch; the agent
// then does nothing and waits for the next heartbeat.
func TestDHCPFetchDisagreeingWithTheHeartbeatDoesNothing(t *testing.T) {
	b, host, _ := dhcpBee(t, "none", "")
	b.convergeDHCP(t.Context(), &desiredDHCP{role: "primary", digest: "sha256:a"}, time.Now())
	if len(host.applied) != 0 {
		t.Fatalf("applied %v from a fetch that said none", host.applied)
	}
}
