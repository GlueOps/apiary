package bee

import (
	"context"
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
)

// desiredDHCP is what the last heartbeat said this host is to DHCP.
type desiredDHCP struct {
	role   string
	digest string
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

	attemptDigest string
	attemptAt     time.Time

	leasesDigest string
	leasesSentAt time.Time
	leasesPollAt time.Time
}

func (s *dhcpState) report() (digest, status, detail string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.appliedDigest, s.status, s.detail
}

// convergeDHCP brings Kea to what the heartbeat said. An absent instruction
// is HOLD: whatever Kea is doing carries on.
func (b *Bee) convergeDHCP(ctx context.Context, d *desiredDHCP, now time.Time) {
	if d == nil {
		return
	}
	s := &b.dhcp
	switch d.role {
	case dhcpRoleNone, dhcpRoleStandby:
		s.mu.Lock()
		changed := s.role != d.role
		s.mu.Unlock()
		if !changed {
			return
		}
		// Stop touches only a Kea apiary configured, so this is safe on a host
		// that never served and on one an operator runs Kea on by hand.
		if err := b.opts.DHCP.Stop(ctx); err != nil {
			slog.ErrorContext(ctx, "could not stop Kea", "role", d.role, "error", err)
			return
		}
		s.mu.Lock()
		s.role, s.appliedDigest, s.status, s.detail = d.role, "", "", ""
		if d.role == dhcpRoleStandby {
			// HA is not built yet. A standby that also answered would make two
			// servers on one segment.
			s.status = kea.StatusStandbyUnsupported
			s.detail = "standby needs Kea's HA hook, which this agent does not configure yet; Kea is not running here"
		}
		s.leasesDigest = ""
		s.mu.Unlock()
		return

	case dhcpRolePrimary:
		b.applyDHCP(ctx, d, now)
		b.reportLeases(ctx, now)
	}
}

func (b *Bee) applyDHCP(ctx context.Context, d *desiredDHCP, now time.Time) {
	s := &b.dhcp
	s.mu.Lock()
	inSync := s.role == dhcpRolePrimary && s.appliedDigest == d.digest && s.status == kea.StatusOK
	backoff := s.attemptDigest == d.digest && now.Sub(s.attemptAt) < dhcpRetryAfter
	s.mu.Unlock()
	if inSync || backoff {
		return
	}

	res, _, err := b.opts.Client.FleetAPI.FleetBeeDhcp(ctx).Execute()
	if err != nil {
		slog.WarnContext(ctx, "could not fetch the desired DHCP state; holding what is running", "error", err)
		return
	}
	if res.GetRole() != dhcpRolePrimary || res.Desired == nil || res.GetDigest() == "" {
		// The assignment moved between the heartbeat and this fetch. The next
		// heartbeat says what it is now.
		return
	}
	digest := res.GetDigest()
	slog.InfoContext(ctx, "applying DHCP state", "digest", digest)
	out := b.opts.DHCP.Apply(ctx, desiredFromAPI(res.Desired), digest)

	s.mu.Lock()
	defer s.mu.Unlock()
	s.role, s.status, s.detail = dhcpRolePrimary, out.Status, out.Detail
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
// is getting old.
func (b *Bee) reportLeases(ctx context.Context, now time.Time) {
	s := &b.dhcp
	s.mu.Lock()
	ready := s.status == kea.StatusOK && now.Sub(s.leasesPollAt) >= leasePollEvery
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
	return out
}
