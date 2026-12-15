package bee

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/glueops/apiary-agent/internal/kea"
)

// fakeDHCPHost is Kea, recorded.
type fakeDHCPHost struct {
	mu       sync.Mutex
	applied  []string
	appliedD []kea.Desired
	stops    int
	result   kea.Result
	leases   []kea.Lease
	ha       kea.HAStatus
	probeErr error
	probes   int
	idErr    error
	idCalls  int
}

const fakeCertSHA = "5e1f"

func (f *fakeDHCPHost) Identity(context.Context) (kea.Identity, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.idCalls++
	if f.idErr != nil {
		return kea.Identity{}, f.idErr
	}
	return kea.Identity{CertPEM: "-----BEGIN CERTIFICATE-----\nAAAA\n-----END CERTIFICATE-----\n", SHA256: fakeCertSHA}, nil
}

func (f *fakeDHCPHost) HAStatus(context.Context) (kea.HAStatus, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.ha, nil
}

func (f *fakeDHCPHost) ProbePeer(context.Context, kea.HA) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.probes++
	return f.probeErr
}

func (f *fakeDHCPHost) Apply(_ context.Context, d kea.Desired, digest string) kea.Result {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.applied = append(f.applied, digest)
	f.appliedD = append(f.appliedD, d)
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

// dhcpServer is the control plane's DHCP endpoints, counting calls.
type dhcpServer struct {
	mu      sync.Mutex
	role    string
	digest  string
	ha      bool
	fetches int
	posts   [][]map[string]any
	certs   []string // raw bodies of certificate uploads
}

func (s *dhcpServer) handler(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	defer s.mu.Unlock()
	w.Header().Set("Content-Type", "application/json")
	switch r.URL.Path {
	case "/api/v1/agent/dhcp":
		s.fetches++
		body := map[string]any{"role": s.role}
		if s.role == "primary" || (s.role == "standby" && s.ha) {
			body["digest"] = s.digest
			desired := map[string]any{
				"network_id": "11111111-1111-1111-1111-111111111111", "bridge": "vmbr0",
				"subnets": []any{map[string]any{
					"id": 1, "cidr": "198.51.100.0/24", "dns_servers": []string{}, "lease_seconds": 3600,
					"renew_seconds": 900, "rebind_seconds": 1800, "pools": []any{}, "reservations": []any{},
				}},
			}
			if s.ha {
				peer := "primary"
				if s.role == "primary" {
					peer = "standby"
				}
				desired["ha"] = map[string]any{
					"this_name": "aaaa", "this_role": s.role, "this_address": "10.0.0.2",
					"peer_name": "bbbb", "peer_role": peer, "peer_address": "10.0.0.3",
					"peer_cert": "PEER", "this_cert_sha256": fakeCertSHA, "port": 8001,
				}
			}
			body["desired"] = desired
		}
		_ = json.NewEncoder(w).Encode(body)
	case "/api/v1/agent/dhcp/ha-cert":
		raw, _ := io.ReadAll(r.Body)
		s.certs = append(s.certs, string(raw))
		_, _ = w.Write([]byte(`{"sha256": "` + fakeCertSHA + `"}`))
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
	d := &desiredDHCP{role: "primary", digest: "sha256:a", haCertSHA256: fakeCertSHA}
	now := time.Now()

	b.convergeDHCP(t.Context(), d, now)
	if len(host.applied) != 1 || host.applied[0] != "sha256:a" {
		t.Fatalf("applied %v", host.applied)
	}
	if digest, status, _, _ := b.dhcp.report(); digest != "sha256:a" || status != kea.StatusOK {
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
	b.convergeDHCP(t.Context(), &desiredDHCP{role: "primary", digest: "sha256:b", haCertSHA256: fakeCertSHA}, now.Add(7*time.Minute))
	if len(host.applied) != 2 || host.applied[1] != "sha256:b" {
		t.Fatalf("applied %v", host.applied)
	}
}

// A7: a failed apply leaves the old digest reported, and is not retried in a
// tight loop.
func TestDHCPFailureIsReportedAndBackedOff(t *testing.T) {
	b, host, s := dhcpBee(t, "primary", "sha256:a")
	host.result = kea.Result{Status: kea.StatusInvalidConfig, Detail: "kea-dhcp4 -t refused the config"}
	d := &desiredDHCP{role: "primary", digest: "sha256:a", haCertSHA256: fakeCertSHA}
	now := time.Now()

	b.convergeDHCP(t.Context(), d, now)
	if digest, status, detail, _ := b.dhcp.report(); digest != "" || status != kea.StatusInvalidConfig || detail == "" {
		t.Fatalf("report = %q %q %q", digest, status, detail)
	}
	b.convergeDHCP(t.Context(), d, now.Add(time.Minute))
	if s.fetches != 1 || len(host.applied) != 1 {
		t.Fatalf("retried within the back-off: %d fetches, applied %v", s.fetches, host.applied)
	}
	if len(s.posts) != 0 {
		t.Fatal("leases were reported from a Kea that is not serving the desired state")
	}
	// Retried after it; the same digest is the same state, so it is not
	// fetched again.
	b.convergeDHCP(t.Context(), d, now.Add(6*time.Minute))
	if len(host.applied) != 2 {
		t.Fatalf("not retried after the back-off: applied %v", host.applied)
	}
}

// R7: a standby whose pair is not ready does not run Kea and says why; a
// host that stops serving stops Kea once, not on every heartbeat.
func TestDHCPStandbyWaitingAndNoneStopKeaOnce(t *testing.T) {
	b, host, s := dhcpBee(t, "standby", "")
	b.convergeDHCP(t.Context(), &desiredDHCP{role: "standby", haCertSHA256: fakeCertSHA}, time.Now())
	if host.stops != 1 || len(host.applied) != 0 || s.fetches != 0 {
		t.Fatalf("standby: stops %d applied %v fetches %d", host.stops, host.applied, s.fetches)
	}
	if _, status, _, _ := b.dhcp.report(); status != kea.StatusWaitingForPeer {
		t.Fatalf("standby status = %q", status)
	}
	b.convergeDHCP(t.Context(), &desiredDHCP{role: "standby", haCertSHA256: fakeCertSHA}, time.Now())
	if host.stops != 1 {
		t.Fatal("stopped again on an unchanged role")
	}

	b.convergeDHCP(t.Context(), &desiredDHCP{role: "none"}, time.Now())
	if host.stops != 2 {
		t.Fatal("none did not stop Kea")
	}
	if digest, status, _, _ := b.dhcp.report(); digest != "" || status != "" {
		t.Fatalf("a host serving nothing reports %q %q", digest, status)
	}
}

// R3: the agent uploads its certificate when the control plane holds another
// or none — the certificate alone — and does not hammer on failure.
func TestDHCPUploadsItsCertificateOnly(t *testing.T) {
	b, _, s := dhcpBee(t, "standby", "")
	now := time.Now()
	b.convergeDHCP(t.Context(), &desiredDHCP{role: "standby"}, now)
	if len(s.certs) != 1 {
		t.Fatalf("uploads = %d, want 1", len(s.certs))
	}
	if strings.Contains(s.certs[0], "PRIVATE KEY") || !strings.Contains(s.certs[0], "BEGIN CERTIFICATE") {
		t.Fatalf("upload body = %s", s.certs[0])
	}
	// Still missing a moment later: not re-sent inside the retry interval.
	b.convergeDHCP(t.Context(), &desiredDHCP{role: "standby"}, now.Add(10*time.Second))
	if len(s.certs) != 1 {
		t.Fatalf("re-sent within the retry interval: %d", len(s.certs))
	}
	// The control plane holds it: nothing more is sent.
	b.convergeDHCP(t.Context(), &desiredDHCP{role: "standby", haCertSHA256: fakeCertSHA}, now.Add(5*time.Minute))
	if len(s.certs) != 1 {
		t.Fatalf("sent although the control plane holds it: %d", len(s.certs))
	}
}

func standbyHA(digest string, partnerRunning bool) *desiredDHCP {
	return &desiredDHCP{role: "standby", digest: digest, haCertSHA256: fakeCertSHA, partnerRunning: &partnerRunning}
}

// R6: a standby does not start Kea while it cannot reach a primary that is
// running Kea, says what to open, and starts once it can.
func TestDHCPStandbyDoesNotStartAgainstARunningPrimaryItCannotReach(t *testing.T) {
	b, host, s := dhcpBee(t, "standby", "sha256:a")
	s.ha = true
	host.probeErr = errors.New("connection refused")
	now := time.Now()

	b.convergeDHCP(t.Context(), standbyHA("sha256:a", true), now)
	if len(host.applied) != 0 {
		t.Fatalf("applied %v against an unreachable running primary", host.applied)
	}
	_, status, detail, _ := b.dhcp.report()
	if status != kea.StatusPartnerUnreachable || !strings.Contains(detail, "TCP 8001") ||
		!strings.Contains(detail, "10.0.0.3") {
		t.Fatalf("report = %q %q", status, detail)
	}

	host.probeErr = nil
	b.convergeDHCP(t.Context(), standbyHA("sha256:a", true), now.Add(30*time.Second))
	if len(host.applied) != 1 || host.appliedD[0].HA == nil || host.appliedD[0].HA.PeerAddress != "10.0.0.3" {
		t.Fatalf("not applied once reachable: %v", host.applied)
	}
}

// R6: with the primary not running Kea, the standby runs without probing:
// that is the failover.
func TestDHCPStandbyRunsWhenThePrimaryIsNotRunning(t *testing.T) {
	b, host, s := dhcpBee(t, "standby", "sha256:a")
	s.ha = true
	host.probeErr = errors.New("connection refused")
	b.convergeDHCP(t.Context(), standbyHA("sha256:a", false), time.Now())
	if len(host.applied) != 1 || host.probes != 0 {
		t.Fatalf("applied %v probes %d", host.applied, host.probes)
	}
}

// R6: a RUNNING standby that loses its primary is not stopped on news the
// control plane may not have caught up with; only once the split has lasted
// past the grace period.
func TestDHCPRunningStandbyStopsOnlyAfterTheGrace(t *testing.T) {
	b, host, s := dhcpBee(t, "standby", "sha256:a")
	s.ha = true
	now := time.Now()
	b.convergeDHCP(t.Context(), standbyHA("sha256:a", false), now)
	if len(host.applied) != 1 {
		t.Fatalf("applied %v", host.applied)
	}

	host.ha = kea.HAStatus{State: "partner-down", Role: "standby", PartnerUnreachable: true}
	host.probeErr = errors.New("i/o timeout")
	b.convergeDHCP(t.Context(), standbyHA("sha256:a", true), now.Add(10*time.Second))
	b.convergeDHCP(t.Context(), standbyHA("sha256:a", true), now.Add(70*time.Second))
	if host.stops != 0 {
		t.Fatalf("stopped inside the grace: %d", host.stops)
	}
	b.convergeDHCP(t.Context(), standbyHA("sha256:a", true), now.Add(10*time.Second+splitBrainGrace))
	if host.stops != 1 {
		t.Fatalf("still running past the grace: stops %d", host.stops)
	}
	if _, status, _, _ := b.dhcp.report(); status != kea.StatusPartnerUnreachable {
		t.Fatalf("status = %q", status)
	}
}

// A standby whose Kea is in touch with its partner is not probed every cycle.
func TestDHCPHealthyStandbyIsNotProbed(t *testing.T) {
	b, host, s := dhcpBee(t, "standby", "sha256:a")
	s.ha = true
	now := time.Now()
	b.convergeDHCP(t.Context(), standbyHA("sha256:a", true), now) // probe ok, applies
	host.ha = kea.HAStatus{State: "hot-standby", Role: "standby"}
	b.convergeDHCP(t.Context(), standbyHA("sha256:a", true), now.Add(time.Minute)) // reads state
	before := host.probes
	b.convergeDHCP(t.Context(), standbyHA("sha256:a", true), now.Add(2*time.Minute))
	if host.probes != before {
		t.Fatalf("a healthy standby was probed: %d -> %d", before, host.probes)
	}
	if _, _, _, ha := b.dhcp.report(); ha.State != "hot-standby" {
		t.Fatalf("HA state reported = %q", ha.State)
	}
}

// R11: in a pair, only the server answering clients reports leases.
func TestDHCPOnlyTheServingServerReportsLeases(t *testing.T) {
	b, host, s := dhcpBee(t, "standby", "sha256:a")
	s.ha = true
	host.leases = []kea.Lease{{IP: "198.51.100.100", MAC: "bc:24:11:aa:bb:cc", State: "assigned"}}
	host.ha = kea.HAStatus{State: "hot-standby", Role: "standby"}
	now := time.Now()
	b.convergeDHCP(t.Context(), standbyHA("sha256:a", false), now)
	b.convergeDHCP(t.Context(), standbyHA("sha256:a", false), now.Add(time.Minute))
	if len(s.posts) != 0 {
		t.Fatalf("a standby in hot-standby reported leases: %d", len(s.posts))
	}
	host.ha = kea.HAStatus{State: "partner-down", Role: "standby", PartnerUnreachable: true}
	b.convergeDHCP(t.Context(), standbyHA("sha256:a", false), now.Add(2*time.Minute))
	b.convergeDHCP(t.Context(), standbyHA("sha256:a", false), now.Add(3*time.Minute))
	if len(s.posts) != 1 {
		t.Fatalf("a standby serving in partner-down did not report: %d", len(s.posts))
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

// Making the identity installs Kea when it is missing; a host whose install
// keeps failing is not retried every cycle.
func TestDHCPIdentityFailureIsBackedOff(t *testing.T) {
	b, host, s := dhcpBee(t, "standby", "")
	host.idErr = errors.New("apt-get install kea-dhcp4-server: 404")
	now := time.Now()
	for i := range 4 {
		b.convergeDHCP(t.Context(), &desiredDHCP{role: "standby"}, now.Add(time.Duration(i)*30*time.Second))
	}
	if host.idCalls != 1 || len(s.certs) != 0 {
		t.Fatalf("identity attempts = %d, uploads = %d", host.idCalls, len(s.certs))
	}
	host.idErr = nil
	b.convergeDHCP(t.Context(), &desiredDHCP{role: "standby"}, now.Add(dhcpRetryAfter+time.Second))
	if host.idCalls != 2 || len(s.certs) != 1 {
		t.Fatalf("after the back-off: attempts = %d, uploads = %d", host.idCalls, len(s.certs))
	}
}
