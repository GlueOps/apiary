package bee

import (
	"context"
	"fmt"
	"log/slog"
	"sync"
	"time"

	apiary "github.com/glueops/apiary/sdk/go"

	"github.com/glueops/apiary-agent/internal/kea"
)

// DHCPHost is Kea on this machine; an interface so convergence can be driven
// in a test without Kea, apt or root.
type DHCPHost interface {
	Apply(ctx context.Context, d kea.Desired, digest string) kea.Result
	Stop(ctx context.Context) error
	Leases(ctx context.Context) ([]kea.Lease, error)
	// Identity is this host's HA certificate, made on first use.
	Identity(ctx context.Context) (kea.Identity, error)
	HAStatus(ctx context.Context) (kea.HAStatus, error)
	// ProbePeer completes an HA heartbeat with the partner over the pinned
	// mutual TLS Kea itself uses.
	ProbePeer(ctx context.Context, ha kea.HA) error
}

const (
	dhcpRoleNone    = "none"
	dhcpRolePrimary = "primary"
	dhcpRoleStandby = "standby"

	// dhcpRetryAfter spaces out retries of a desired state that failed, so a
	// host with a broken apt mirror is not installing every two seconds.
	dhcpRetryAfter = 5 * time.Minute
	// leasePollEvery and leaseResendEvery: leases are read at most every 30s
	// and sent when they change, and at least every five minutes regardless,
	// so the control plane can tell a quiet network from a silent server.
	leasePollEvery   = 30 * time.Second
	leaseResendEvery = 5 * time.Minute
	// dhcpHoldMax bounds how long one convergence keeps the report loop marked
	// alive; an apt install on a slow mirror is the long case.
	dhcpHoldMax = 15 * time.Minute

	// identityRecheck is how often the HA certificate on disk is re-read,
	// which is when one close to expiry is replaced.
	identityRecheck = time.Hour
	// certRetryAfter spaces out failed certificate uploads.
	certRetryAfter = time.Minute
	// splitBrainGrace is how long a RUNNING standby tolerates being unable to
	// reach a primary the control plane still calls running, before it stops.
	// Longer than the control plane takes to notice a dead primary (90s), so
	// a standby that has just, correctly, taken over is not stopped on the
	// strength of news that is out of date.
	splitBrainGrace = 2 * time.Minute
)

// desiredDHCP is what the last heartbeat said this host is to DHCP.
type desiredDHCP struct {
	role   string
	digest string
	// haCertSHA256 is the certificate the control plane holds for this
	// server; "" when none.
	haCertSHA256 string
	// partnerRunning is set for a standby in a ready pair.
	partnerRunning *bool
}

// dhcpState is what this process has established about DHCP on this host.
// It starts empty after a restart, so the first heartbeat reports nothing
// applied and the host re-applies, which is a reload of an identical config.
type dhcpState struct {
	mu            sync.Mutex
	role          string // the role last acted on
	appliedDigest string
	status        string
	detail        string
	ha            kea.HAStatus

	attemptDigest string
	attemptAt     time.Time

	// The desired state last fetched, for its HA half: a standby probes the
	// partner it names on every cycle, not only when the digest moves.
	fetched       *kea.Desired
	fetchedDigest string

	identity   kea.Identity
	identityAt time.Time
	// identityFailAt spaces out retries: making the identity installs Kea
	// when it is missing, and a broken apt mirror must not be hit every cycle.
	identityFailAt time.Time
	certTryAt      time.Time

	// probeFailSince is when a running standby first failed to reach a
	// primary the control plane calls running; zero while it can.
	probeFailSince time.Time

	leasesDigest string
	leasesSentAt time.Time
	leasesPollAt time.Time
}

func (s *dhcpState) report() (digest, status, detail string, ha kea.HAStatus) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.appliedDigest, s.status, s.detail, s.ha
}

// convergeDHCP brings Kea to what the heartbeat said. An absent instruction
// is HOLD: whatever Kea is doing carries on.
func (b *Bee) convergeDHCP(ctx context.Context, d *desiredDHCP, now time.Time) {
	if d == nil {
		return
	}
	switch d.role {
	case dhcpRoleNone:
		b.stopDHCP(ctx, d.role, "", "")
		return
	case dhcpRolePrimary, dhcpRoleStandby:
	default:
		return
	}

	b.ensureHACert(ctx, d, now)
	if d.role == dhcpRoleStandby && d.digest == "" {
		// Not half a pair: a standby runs only with HA, and HA only once both
		// agents have reported a certificate.
		b.stopDHCP(ctx, d.role, kea.StatusWaitingForPeer,
			"waiting for both servers' agents to report their HA certificates; Kea is not running here until then")
		return
	}
	if d.role == dhcpRoleStandby && !b.standbyMayRun(ctx, d, now) {
		return
	}
	b.applyDHCP(ctx, d, now)
	b.readHAStatus(ctx)
	b.reportLeases(ctx, now)
}

// stopDHCP stops a Kea that apiary configured, once per change of what this
// host is, and records why.
func (b *Bee) stopDHCP(ctx context.Context, role, status, detail string) {
	s := &b.dhcp
	s.mu.Lock()
	same := s.role == role && s.status == status && s.appliedDigest == ""
	s.mu.Unlock()
	if same {
		return
	}
	// Stop touches only a Kea apiary configured, so this is safe on a host
	// that never served and on one an operator runs Kea on by hand.
	if err := b.opts.DHCP.Stop(ctx); err != nil {
		slog.ErrorContext(ctx, "could not stop Kea", "role", role, "error", err)
		return
	}
	s.mu.Lock()
	s.role, s.appliedDigest, s.status, s.detail = role, "", status, detail
	s.ha = kea.HAStatus{}
	s.attemptDigest, s.leasesDigest = "", ""
	s.mu.Unlock()
}

// ensureHACert uploads this host's HA certificate when the control plane
// holds a different one, or none. Only the certificate: the key stays here.
func (b *Bee) ensureHACert(ctx context.Context, d *desiredDHCP, now time.Time) {
	s := &b.dhcp
	s.mu.Lock()
	id, stale := s.identity, now.Sub(s.identityAt) >= identityRecheck
	backoff := now.Sub(s.identityFailAt) < dhcpRetryAfter
	s.mu.Unlock()
	if (id.SHA256 == "" || stale) && !backoff {
		got, err := b.opts.DHCP.Identity(ctx)
		if err != nil {
			slog.WarnContext(ctx, "could not make or read this host's HA certificate", "error", err)
			s.mu.Lock()
			s.identityFailAt = now
			s.mu.Unlock()
			return
		}
		id = got
		s.mu.Lock()
		s.identity, s.identityAt = got, now
		s.mu.Unlock()
	}
	if id.SHA256 == "" || d.haCertSHA256 == id.SHA256 {
		return
	}
	s.mu.Lock()
	wait := now.Sub(s.certTryAt) < certRetryAfter
	if !wait {
		s.certTryAt = now
	}
	s.mu.Unlock()
	if wait {
		return
	}
	res, _, err := b.opts.Client.FleetAPI.FleetBeeDhcpHaCert(ctx).
		AgentDHCPHACertRequestBody(*apiary.NewAgentDHCPHACertRequestBody(id.CertPEM)).Execute()
	if err != nil {
		slog.WarnContext(ctx, "could not report this host's HA certificate", "error", err)
		return
	}
	slog.InfoContext(ctx, "reported this host's HA certificate", "sha256", res.GetSha256())
}

// standbyMayRun is the guard against two servers serving one segment.
//
// Kea on a standby that starts unable to reach its partner declares the
// partner down and serves, and so does one that loses its partner later.
// Both are right when the primary is down and wrong when only the path
// between them is blocked, and Kea cannot tell the two apart. The control
// plane can: it hears from the primary's agent. So a standby runs Kea when
// the primary is not running Kea, or when this agent can complete an HA
// heartbeat with it, and otherwise stops — at once when it is not yet
// running, and after splitBrainGrace when it is.
func (b *Bee) standbyMayRun(ctx context.Context, d *desiredDHCP, now time.Time) bool {
	s := &b.dhcp
	if d.partnerRunning == nil || !*d.partnerRunning {
		s.mu.Lock()
		s.probeFailSince = time.Time{}
		s.mu.Unlock()
		return true
	}
	s.mu.Lock()
	running := s.role == dhcpRoleStandby && s.appliedDigest != ""
	healthy := running && s.ha.State != "" && !s.ha.PartnerUnreachable
	s.mu.Unlock()
	if healthy {
		// Kea is in touch with its partner, which says all a probe would.
		s.mu.Lock()
		s.probeFailSince = time.Time{}
		s.mu.Unlock()
		return true
	}

	desired, digest, ok := b.fetchDesired(ctx, d)
	if !ok {
		return running // HOLD: keep whatever Kea is doing
	}
	if desired.HA == nil {
		return false
	}
	err := b.opts.DHCP.ProbePeer(ctx, *desired.HA)
	if err == nil {
		s.mu.Lock()
		s.probeFailSince = time.Time{}
		s.mu.Unlock()
		return true
	}

	s.mu.Lock()
	if s.probeFailSince.IsZero() {
		s.probeFailSince = now
	}
	since := s.probeFailSince
	s.mu.Unlock()
	if running && now.Sub(since) < splitBrainGrace {
		slog.WarnContext(ctx, "cannot reach the primary's HA listener while the control plane says "+
			"it is running; keeping Kea up for now in case the primary has just failed",
			"error", err, "failing_for", now.Sub(since).Round(time.Second))
		return true
	}
	addr := fmt.Sprintf("%s:%d", desired.HA.PeerAddress, desired.HA.Port)
	detail := fmt.Sprintf("cannot reach the primary's HA listener at %s while the primary is running Kea, "+
		"so Kea is stopped here to keep the two from both serving. Allow TCP %d between %s and %s. (%v)",
		addr, desired.HA.Port, desired.HA.ThisAddress, desired.HA.PeerAddress, err)
	b.stopDHCP(ctx, dhcpRoleStandby, kea.StatusPartnerUnreachable, "")
	s.mu.Lock()
	s.detail = truncate(detail, 500)
	// Kept, so the next cycle probes the same partner without a fetch.
	s.fetched, s.fetchedDigest = desired, digest
	s.mu.Unlock()
	return false
}

// fetchDesired returns the desired state the heartbeat's digest names,
// fetching it only when the one held is for another digest.
func (b *Bee) fetchDesired(ctx context.Context, d *desiredDHCP) (*kea.Desired, string, bool) {
	s := &b.dhcp
	s.mu.Lock()
	if s.fetched != nil && s.fetchedDigest == d.digest {
		f, dg := s.fetched, s.fetchedDigest
		s.mu.Unlock()
		return f, dg, true
	}
	s.mu.Unlock()

	res, _, err := b.opts.Client.FleetAPI.FleetBeeDhcp(ctx).Execute()
	if err != nil {
		slog.WarnContext(ctx, "could not fetch the desired DHCP state; holding what is running", "error", err)
		return nil, "", false
	}
	if res.GetRole() != d.role || res.Desired == nil || res.GetDigest() == "" {
		// The assignment moved between the heartbeat and this fetch. The next
		// heartbeat says what it is now.
		return nil, "", false
	}
	desired := desiredFromAPI(res.Desired)
	s.mu.Lock()
	s.fetched, s.fetchedDigest = &desired, res.GetDigest()
	s.mu.Unlock()
	return &desired, res.GetDigest(), true
}

// readHAStatus records Kea's HA state for the heartbeat.
func (b *Bee) readHAStatus(ctx context.Context) {
	s := &b.dhcp
	s.mu.Lock()
	ok := s.status == kea.StatusOK
	s.mu.Unlock()
	if !ok {
		return
	}
	st, err := b.opts.DHCP.HAStatus(ctx)
	if err != nil {
		slog.WarnContext(ctx, "could not read Kea's HA state", "error", err)
		return
	}
	s.mu.Lock()
	if s.ha != st {
		slog.InfoContext(ctx, "Kea HA state", "state", st.State, "partner_unreachable", st.PartnerUnreachable)
	}
	s.ha = st
	s.mu.Unlock()
}

func (b *Bee) applyDHCP(ctx context.Context, d *desiredDHCP, now time.Time) {
	s := &b.dhcp
	s.mu.Lock()
	inSync := s.role == d.role && s.appliedDigest == d.digest && s.status == kea.StatusOK
	backoff := s.attemptDigest == d.digest && now.Sub(s.attemptAt) < dhcpRetryAfter
	s.mu.Unlock()
	if inSync || backoff {
		return
	}

	desired, digest, ok := b.fetchDesired(ctx, d)
	if !ok {
		return
	}
	slog.InfoContext(ctx, "applying DHCP state", "role", d.role, "digest", digest, "ha", desired.HA != nil)
	out := b.opts.DHCP.Apply(ctx, *desired, digest)

	s.mu.Lock()
	defer s.mu.Unlock()
	s.role, s.status, s.detail = d.role, out.Status, out.Detail
	s.attemptDigest, s.attemptAt = digest, now
	if out.Status == kea.StatusOK {
		s.appliedDigest = digest
		slog.InfoContext(ctx, "DHCP state applied", "digest", digest)
		return
	}
	// appliedDigest stays what Kea is still serving, so the control plane
	// keeps showing this host as diverged, which it is.
	slog.ErrorContext(ctx, "could not apply DHCP state", "status", out.Status, "detail", out.Detail)
}

// reportLeases sends Kea's leases when they changed, or when the last report
// is getting old, while this server is the one serving.
func (b *Bee) reportLeases(ctx context.Context, now time.Time) {
	s := &b.dhcp
	s.mu.Lock()
	// Only the server answering clients reports: in a pair that is one of
	// the two, and a standby's copy, however close, is not the one in use.
	serving := s.status == kea.StatusOK && (s.fetched == nil || s.fetched.HA == nil || s.ha.Serving())
	ready := serving && now.Sub(s.leasesPollAt) >= leasePollEvery
	if ready {
		s.leasesPollAt = now
	}
	s.mu.Unlock()
	if !ready {
		return
	}
	leases, err := b.opts.DHCP.Leases(ctx)
	if err != nil {
		slog.WarnContext(ctx, "could not read Kea's leases", "error", err)
		return
	}
	digest := kea.LeasesDigest(leases)
	s.mu.Lock()
	fresh := digest == s.leasesDigest && now.Sub(s.leasesSentAt) < leaseResendEvery
	s.mu.Unlock()
	if fresh {
		return
	}

	lines := make([]apiary.DHCPLeaseLine, 0, len(leases))
	for _, l := range leases {
		line := *apiary.NewDHCPLeaseLine(l.IP, l.MAC, l.State)
		if l.ClientID != "" {
			line.SetClientId(l.ClientID)
		}
		if l.Hostname != "" {
			line.SetHostname(l.Hostname)
		}
		if !l.ExpiresAt.IsZero() {
			line.SetExpiresAt(l.ExpiresAt)
		}
		lines = append(lines, line)
	}
	res, _, err := b.opts.Client.FleetAPI.FleetBeeDhcpLeases(ctx).
		AgentDHCPLeasesRequestBody(*apiary.NewAgentDHCPLeasesRequestBody(lines)).Execute()
	if err != nil {
		slog.WarnContext(ctx, "could not report DHCP leases", "leases", len(lines), "error", err)
		return
	}
	if res.GetDropped() > 0 {
		slog.WarnContext(ctx, "the control plane dropped some DHCP leases",
			"kept", res.GetKept(), "dropped", res.GetDropped())
	}
	s.mu.Lock()
	s.leasesDigest, s.leasesSentAt = digest, now
	s.mu.Unlock()
}

func desiredFromAPI(d *apiary.DHCPDesired) kea.Desired {
	out := kea.Desired{
		NetworkID: d.GetNetworkId(), Bridge: d.GetBridge(), MACPrefix: d.GetMacPrefix(),
		ServerIdentifier: d.GetServerIdentifier(), NextServer: d.GetNextServer(), BootFile: d.GetBootFile(),
	}
	for _, s := range d.GetSubnets() {
		sub := kea.Subnet{
			ID: int(s.GetId()), CIDR: s.GetCidr(), Gateway: s.GetGateway(), DNSServers: s.GetDnsServers(),
			LeaseSeconds: int(s.GetLeaseSeconds()), RenewSeconds: int(s.GetRenewSeconds()),
			RebindSeconds: int(s.GetRebindSeconds()),
		}
		for _, p := range s.GetPools() {
			sub.Pools = append(sub.Pools, kea.Pool{First: p.GetFirst(), Last: p.GetLast()})
		}
		for _, r := range s.GetReservations() {
			sub.Reservations = append(sub.Reservations, kea.Reservation{IP: r.GetIp(), MAC: r.GetMac()})
		}
		out.Subnets = append(out.Subnets, sub)
	}
	if ha, ok := d.GetHaOk(); ok && ha != nil {
		out.HA = &kea.HA{
			ThisName: ha.GetThisName(), ThisRole: ha.GetThisRole(), ThisAddress: ha.GetThisAddress(),
			PeerName: ha.GetPeerName(), PeerRole: ha.GetPeerRole(), PeerAddress: ha.GetPeerAddress(),
			PeerCert: ha.GetPeerCert(), Port: int(ha.GetPort()),
		}
	}
	return out
}

func truncate(s string, n int) string {
	if len(s) > n {
		return s[:n]
	}
	return s
}
