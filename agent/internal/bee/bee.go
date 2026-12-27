// Package bee is the fleet agent's runtime: two loops over one local database.
//
// The split is the design, not an implementation detail.
//
//	report loop   owns ALL network I/O — heartbeat, claim, ship logs, report
//	execute loop  owns ALL local work  — never touches the network
//
// They meet only through the store. That is what lets a bee keep heartbeating
// through a twenty-minute `apt upgrade`: the loop doing the upgrading is not the
// loop answering "are you alive". Every other arrangement — one loop, or two
// that share a client — ends with a long task starving liveness, and a control
// plane concluding a working hypervisor is dead in the middle of a rotation.
//
// It also makes crash recovery ordinary. The store is the source of truth, both
// loops read it on start, and neither reconstructs anything from memory that did
// not survive the reboot it just performed.
package bee

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"runtime/debug"
	"sync"
	"sync/atomic"
	"time"

	"github.com/glueops/apiary-agent/internal/firewall"
	"github.com/glueops/apiary-agent/internal/fleetops"
	"github.com/glueops/apiary-agent/internal/kea"
	"github.com/glueops/apiary-agent/internal/selfupgrade"
	"github.com/glueops/apiary-agent/internal/store"
	apiary "github.com/glueops/apiary/sdk/go"
)

// Executor performs one kind of task. It receives an Env whose logging goes to
// the LOCAL outbox — an executor never speaks to the control plane, so a network
// outage mid-upgrade can neither block nor fail the upgrade.
type Executor func(ctx context.Context, t store.Task, e *Env) error

// Env is what an executor may do besides its own work.
type Env struct {
	// Logf appends a line to the outbox; the report loop ships it.
	Logf func(stream, format string, args ...any)
	// Phase records what is happening now, so an operator watching a rotation
	// sees progress rather than a spinner.
	Phase func(phase string)
	// Declare announces, BEFORE the interrupting action, how long this host
	// expects to be unreachable. Synchronous, and it returns an error if the
	// control plane did not acknowledge: an executor about to reboot must not
	// proceed believing the declaration landed, because the entire point is that
	// the control plane knows before the silence starts.
	Declare func(ctx context.Context, d time.Duration, reason string) error
	// SetResult records the task's structured outcome — a JSON object — which is
	// sent with its terminal report. Stored locally as it is set, so a result
	// survives the agent dying before the report lands. Call it again to replace
	// it; the last value wins. A value that does not marshal is logged and dropped.
	SetResult func(v any)
}

type Options struct {
	Store        *store.Store
	Client       *apiary.APIClient
	AgentVersion string

	HeartbeatWait time.Duration
	IdleBackoff   time.Duration
	LogBatch      int

	// FirewallRunner executes the commands that load a ruleset. A dependency so
	// the convergence path can be driven in a test without nft and without the
	// ability to break the machine running it — which matters more here than
	// anywhere else in this agent, because the failure mode is an unreachable
	// host rather than a failed task.
	FirewallRunner firewall.Runner

	// Fleet is what cluster convergence acts through. Zero-valued on a host that
	// is not a Proxmox node, which is deliberate: such a host runs the agent
	// perfectly well and simply cannot converge cluster membership, and an agent
	// that would not start without a hypervisor could not be deployed ahead of
	// one.
	Fleet fleetops.Deps

	// DHCP is Kea on this host. Nil means the real one, driven through
	// FirewallRunner.
	DHCP DHCPHost
}

type Bee struct {
	opts      Options
	executors map[string]Executor
	notify    *notifier

	// backPending is set until the control plane has ACCEPTED a "back" report.
	// Back is sent at start-up, which is exactly when the network is least
	// likely to answer: network-online.target on a Proxmox host means ifupdown
	// finished, not that DNS resolves, and a bridge still in its forwarding
	// delay drops the first lookups. Carried on every heartbeat until one lands,
	// so a failed first attempt is a retry rather than a lost report.
	backPending atomic.Bool

	// corosyncReload repairs a running corosync left behind its own
	// configuration file; see fleetops.CorosyncReload.
	corosyncReload *fleetops.CorosyncReload

	// firewall is what this host is enforcing, as established by this process.
	firewall appliedFirewall

	// membership is the cluster composition this host has converged on, and
	// desiredMembership what the last heartbeat said it should be. The same pair
	// as the firewall's above, acted on in the same place in the loop.
	membership        appliedMembership
	desiredMembership atomic.Value

	// lastComposition is what this agent most recently converged on, kept so the
	// loop can re-check it against live observation rather than trusting that a
	// revision it once reached is still true.
	lastComposition atomic.Value

	// warnedNoClient is the last revision this agent complained it could not
	// converge, so a host with no Proxmox token says so once per change rather
	// than on every heartbeat forever.
	warnedNoClient atomic.Int64

	// desiredFirewall is what the last heartbeat said it should be. Nil means
	// hold.
	desiredFirewall atomic.Value

	// dhcp is what this process has established about Kea here, and
	// desiredDHCP what the last heartbeat said. Nil means hold.
	dhcp        dhcpState
	desiredDHCP atomic.Value

	// sendDigest is cleared the first time a control plane rejects the agent
	// digest as an unknown field, which is how an older server answers a newer
	// agent. Starts true.
	sendDigest atomic.Bool

	// declareMu serialises Declare against the report loop's own heartbeat, so a
	// declaration cannot be lost to a heartbeat that raced it.
	declareMu sync.Mutex
}

func New(opts Options, executors map[string]Executor) *Bee {
	if opts.HeartbeatWait <= 0 {
		opts.HeartbeatWait = 25 * time.Second
	}
	if opts.FirewallRunner == nil {
		opts.FirewallRunner = firewall.OSRunner{}
	}
	if opts.DHCP == nil {
		opts.DHCP = kea.NewHost(opts.FirewallRunner)
	}
	if opts.IdleBackoff <= 0 {
		opts.IdleBackoff = 2 * time.Second
	}
	if opts.LogBatch <= 0 {
		opts.LogBatch = 200
	}
	b := &Bee{opts: opts, executors: executors, notify: newNotifier()}
	if opts.Fleet.Runner != nil {
		b.corosyncReload = &fleetops.CorosyncReload{Runner: opts.Fleet.Runner}
	}
	// Sent until a control plane says it does not know the field. See the 422
	// handling in heartbeatLocked.
	b.sendDigest.Store(true)
	return b
}

func (b *Bee) Run(ctx context.Context) error {
	// Both loops stamp liveness before anything else, so the watchdog does not
	// see them as stale during start-up and restart the agent while it is coming
	// up — which would be a boot loop that looks like a crash loop.
	now := time.Now().UnixNano()
	b.notify.reportAlive.Store(now)
	b.notify.executeAlive.Store(now)

	var wg sync.WaitGroup
	wg.Add(3)
	go func() { defer wg.Done(); b.reportLoop(ctx) }()
	go func() { defer wg.Done(); b.executeLoop(ctx) }()
	go func() { defer wg.Done(); b.notify.Watchdog(ctx) }()

	b.notify.Ready()
	b.notify.Status("waiting for work")

	wg.Wait()
	b.notify.Stopping()
	return ctx.Err()
}

func (b *Bee) reportLoop(ctx context.Context) {
	for {
		if ctx.Err() != nil {
			return
		}
		b.notify.reportAlive.Store(time.Now().UnixNano())

		// Logs before status: a task that has just failed should have its output
		// on the server before its outcome, so whoever sees "failed" can already
		// read why.
		if err := b.shipLogs(ctx); err != nil {
			slog.WarnContext(ctx, "could not ship logs", "error", err)
		}
		if err := b.reportTerminal(ctx); err != nil {
			slog.WarnContext(ctx, "could not report task outcome", "error", err)
		}

		if _, err := b.heartbeat(ctx, heartbeatOpts{wait: b.opts.HeartbeatWait}); err != nil {
			slog.WarnContext(ctx, "heartbeat failed", "error", err)
		}

		// AFTER the heartbeat returns and its lock is released. Convergence
		// confirms itself with a heartbeat of its own, and running it inside the
		// one that delivered the instruction would deadlock on declareMu.
		if d, _ := b.desiredFirewall.Load().(*desiredFirewall); d != nil {
			b.converge(ctx, d.revision, d.digest)
		}

		// Cluster membership, in the same place and for the same reason: it can
		// take minutes and it confirms itself by re-reading the cluster, neither
		// of which belongs inside the heartbeat that delivered it.
		//
		// AFTER the firewall on purpose. A host converging into a cluster it has
		// not yet been given rules for should get the rules first — the join
		// restarts pve-cluster and corosync, and doing that on a host whose
		// management access is not yet established is how one becomes unreachable
		// at the moment it most needs not to be.
		if d, _ := b.desiredMembership.Load().(*desiredMembership); d != nil {
			release := b.notify.holdReportAlive(ctx, membershipHoldMax)
			b.convergeMembership(ctx, d.revision, d.digest)
			release()
		}

		// DHCP after membership: a host joining a cluster should do that first,
		// and Kea on it is independent of both. Held alive for the length of an
		// apt install on a slow mirror.
		if d, _ := b.desiredDHCP.Load().(*desiredDHCP); d != nil {
			release := b.notify.holdReportAlive(ctx, dhcpHoldMax)
			b.convergeDHCP(ctx, d, time.Now())
			release()
		}

		// EVERY cycle, not only while a composition is being converged. The drift
		// it repairs is on a member that is already converged by every measure
		// convergence has — its files and pmxcfs agree with the composition; only
		// corosync's loaded configuration is stale — so the membership path above
		// has nothing to act on, and it is the NEWCOMER that cannot become
		// quorate.
		b.corosyncReload.Check(ctx, func(format string, args ...any) {
			slog.WarnContext(ctx, "membership: "+fmt.Sprintf(format, args...))
		})

		// ALWAYS pause, whether or not a task came back.
		//
		// The obvious version — loop immediately when a task arrives — spins at
		// full speed, because the control plane hands a bee the task it ALREADY
		// HOLDS on every heartbeat. That re-delivery is deliberate (it is how a
		// crashed bee resumes), so "a task came back" is not the same as "there
		// is new work", and treating it that way had one agent exhaust a 200/min
		// rate limit within a minute of picking up its first task.
		//
		// Latency does not suffer: the long poll is what makes pickup prompt,
		// and the execute loop is already watching the store independently.
		if !sleep(ctx, b.opts.IdleBackoff) {
			return
		}
	}
}

// membershipHoldMax bounds how long a membership convergence keeps the report
// loop marked alive. A join is pvecm add, bounded by fleetops.JoinTimeout, plus
// a four-minute settle window, so ten minutes covers a slow one with room to
// spare and still lets the watchdog restart an agent that is genuinely stuck.
// JoinTimeout plus the settle window must stay below it: when it did not bound
// pvecm add, a join that hung ended in the watchdog restarting the agent.
const membershipHoldMax = 10 * time.Minute

// executeHoldMax bounds how long one task keeps the execute loop marked alive.
// An hour covers a slow dist-upgrade on a slow mirror. A task still running past
// it lets the watchdog restart the agent, which is safe for the long one that
// matters: its package steps run in their own systemd units and are re-attached
// on restart.
const executeHoldMax = time.Hour

type heartbeatOpts struct {
	wait              time.Duration
	unavailableFor    time.Duration
	unavailableReason string
	back              bool
}

func (b *Bee) heartbeat(ctx context.Context, o heartbeatOpts) (bool, error) {
	b.declareMu.Lock()
	defer b.declareMu.Unlock()
	return b.heartbeatLocked(ctx, o)
}

// heartbeatLocked is heartbeat with declareMu already held, so the 422 retry
// above can re-enter without deadlocking on a lock it is already inside.
func (b *Bee) heartbeatLocked(ctx context.Context, o heartbeatOpts) (bool, error) {

	body := *apiary.NewHeartbeatRequestBody()
	body.SetAgentVersion(b.opts.AgentVersion)
	// The digest of the binary actually running. The control plane decides
	// whether this host needs upgrading on this rather than on the version,
	// because a version is a label somebody stamped and only a release stamps the
	// server and the binaries it serves from one tag.
	//
	// Withheld once a control plane has rejected it — see sendDigest.
	if b.sendDigest.Load() {
		if d, err := selfupgrade.SelfDigest(); err == nil {
			body.SetAgentDigest(d)
		}
	}
	body.SetWaitSeconds(int64(o.wait.Seconds()))
	// Reported every time, so convergence is a fact the control plane observes
	// rather than one it assumes from having published.
	if rev, digest := b.firewall.get(); rev > 0 && digest != "" {
		body.SetAppliedFirewallRevision(int64(rev))
		body.SetAppliedFirewallDigest(digest)
	}
	// What Kea here is doing, once this process has established anything.
	if digest, status, detail, ha := b.dhcp.report(); status != "" {
		body.SetDhcpStatus(status)
		if digest != "" {
			body.SetAppliedDhcpDigest(digest)
		}
		if detail != "" {
			body.SetDhcpDetail(detail)
		}
		if ha.State != "" {
			body.SetDhcpHaState(ha.State)
		}
		if ha.PartnerUnreachable {
			body.SetDhcpHaPartnerUnreachable(true)
		}
	}
	// What this host is actually running, counted from /etc/pve.
	//
	// The control plane records it only while this machine is in no cluster,
	// which is the gap the per-cluster capacity sync structurally cannot see —
	// and the state a machine is in when it is about to join one, where a wrong
	// zero means the arrival gate waves through a join that discards guests.
	//
	// A failure to count is silence, not zero. Sending zero because a read
	// failed would assert an observation nobody made.
	if n, err := CountLocalGuests(); err == nil {
		body.SetObservedGuests(int64(n))
	}

	// What this host can SEE of its own cluster. The control plane cannot learn
	// this soundly any other way for the states that matter: its capacity sync
	// reads per CLUSTER, so a machine in no cluster is never observed by it, and
	// fleetless is exactly the state a machine is in when it is about to join
	// one.
	//
	// A FAILED read sends nothing rather than sending empty. Empty means
	// standalone, which is an observation the control plane's gates act on, and
	// inventing it because pveproxy was restarting is how a gate reasons from a
	// fact nobody established.
	if obs := b.observeCluster(ctx); obs != nil {
		body.SetObservedCluster(obs.Cluster)
		body.SetObservedMembers(obs.Members)
		body.SetObservedQuorate(obs.Quorate)
		// What pmxcfs calls this host, and ONLY while it is in a cluster.
		//
		// An arrival records membership before the machine has a node name, and
		// this is what fills it in — a row left with a NULL name is one the
		// capacity sync cannot match, so it adopts the node as new and the cluster
		// ends up holding two rows for one machine.
		//
		// But a node name means nothing outside a cluster, which is why a
		// departure clears it along with the hive. /etc/pve/.members keeps
		// reporting one on a standalone host, so sending it unconditionally put
		// the name straight back onto a machine that had just been departed —
		// observed on pve5, fleetless and still called pve5.
		if obs.Cluster != "" {
			if n := b.localNodeName(); n != "" {
				body.SetObservedNode(n)
			}
		}
	}
	// This host's own certificate fingerprint, which is what a PEER needs to join
	// through it. Read fresh, because updatecerts reissues it and a join and a
	// departure both run that.
	if fp, err := fleetops.LocalFingerprint(); err == nil {
		body.SetObservedFingerprint(fp)
	}
	// This host's own SSH host keys, which a PEER pins before pvecm add runs
	// ssh-copy-id. Sent every heartbeat rather than captured once at onboarding:
	// a stored snapshot goes stale when a host is rebuilt, and a stale pin fails
	// a join as loudly as a missing one. Public material only.
	if hk, err := fleetops.LocalHostKeys(); err == nil {
		body.SetObservedHostKeys(hk)
	}
	// This host's root PUBLIC key, which a cluster must trust before this host
	// can join it. Changes when a departure rotates this node's identity, which
	// is exactly when the cluster's copy goes stale.
	if rk, err := fleetops.LocalRootKey(); err == nil {
		body.SetObservedRootKey(rk)
	}
	// How many of the HIVE's secrets this host still holds.
	//
	// Reported so a disarm can be VERIFIED rather than trusted: the task's exit
	// status is this agent's own account of its work, and the whole purpose of
	// the step is that these files stop existing. A count carries no material.
	//
	// Sent every heartbeat, not only after a disarm, because a node holding them
	// and no longer in the cluster is a standing exposure however it got there —
	// including a disarm that never ran because the host had no agent.
	body.SetObservedClusterSecrets(int64(fleetops.HeldClusterSecrets()))
	// Whether a corosync configuration is still on disk, which is a DIFFERENT
	// question from whether the hive's secrets are. A node with neither is
	// finished; a node with no secrets but a config left is detached and not
	// converted, and the control plane could not tell those apart from a count
	// alone.
	body.SetObservedClusterConfig(fleetops.CarriesClusterConfig())
	// Every address this host has, so the control plane can recognise it by any
	// of them (a dual-stack host dials out on one family and is listed by its
	// cluster under the other) and reach it on one that answers.
	if addrs := hostAddresses(); len(addrs) > 0 {
		body.SetObservedAddresses(addrs)
	}
	if rev, digest := b.membership.get(); rev > 0 && digest != "" {
		body.SetAppliedMembershipRevision(int64(rev))
		body.SetAppliedMembershipDigest(digest)
	}

	// A fresh declaration wins over a pending "back": a host that has just
	// announced another reboot is not back, whatever the last boot left owed.
	back := o.back || (o.unavailableFor == 0 && b.backPending.Load())
	if back {
		body.SetBack(true)
	} else if o.unavailableFor > 0 {
		body.SetUnavailableForSeconds(int64(o.unavailableFor.Seconds()))
		body.SetUnavailableReason(o.unavailableReason)
	}

	res, httpRes, err := b.opts.Client.FleetAPI.FleetBeeHeartbeat(ctx).HeartbeatRequestBody(body).Execute()
	if err != nil {
		// A 422 means the control plane refused the BODY, and the only field this
		// agent sends that an older one may not know is the digest. huma rejects an
		// unknown body field before the handler runs, so an agent newer than its
		// control plane would otherwise fail every heartbeat and look offline while
		// being perfectly healthy.
		//
		// Self-upgrade normally makes this impossible — the binary comes FROM the
		// control plane, so an agent cannot be newer than the server that served it
		// — but a rolling deploy has both versions live at once, and a
		// hand-installed agent has no such guarantee at all.
		//
		// Stopped rather than retried per request: once a control plane has said it
		// does not know the field, sending it again only produces the same 422.
		if httpRes != nil && httpRes.StatusCode == http.StatusUnprocessableEntity &&
			b.sendDigest.Swap(false) {
			slog.WarnContext(ctx, "the control plane rejected the agent digest; "+
				"it is older than this agent. Continuing without it — upgrades will be "+
				"decided on the version instead, which cannot converge if the two disagree")
			return b.heartbeatLocked(ctx, o)
		}
		return false, err
	}
	if back {
		b.backPending.Store(false)
	} else if o.unavailableFor > 0 {
		// Declared unavailable again; any "back" still owed is superseded.
		b.backPending.Store(false)
	}
	// Recorded, not acted on here. Converging takes seconds and can roll back with
	// its own heartbeat, and doing that while holding declareMu would deadlock
	// against the confirm — so the report loop acts on it once the lock is gone.
	if fw, ok := res.GetFirewallOk(); ok && fw != nil {
		b.desiredFirewall.Store(&desiredFirewall{
			revision: int(fw.GetRevision()), digest: fw.GetDigest(),
		})
	} else {
		// Absent means HOLD. Cleared rather than left standing, so a machine that
		// leaves its fleet stops being told to converge on that fleet's policy.
		b.desiredFirewall.Store((*desiredFirewall)(nil))
	}
	if m, ok := res.GetMembershipOk(); ok && m != nil {
		b.desiredMembership.Store(&desiredMembership{
			revision: int(m.GetRevision()), digest: m.GetDigest(),
		})
	} else {
		// ABSENT MEANS HOLD, AND HOLDING MEANS FORGETTING WHAT WAS ASKED FOR.
		//
		// This branch did not exist, so a revision once advertised was stored
		// forever. When a machine is departed its hive_id goes and the control
		// plane rightly stops advertising anything — but the agent kept the last
		// value, kept deciding it was diverged, kept fetching a composition that
		// was now empty, and logged "named a revision but returned no
		// composition" in a tight loop. Observed on pve5 at roughly one line every
		// two seconds, indefinitely.
		//
		// Clearing is what HOLD actually means here: do nothing, rather than keep
		// acting on an instruction that has been withdrawn.
		b.desiredMembership.Store((*desiredMembership)(nil))
	}

	// Absent means HOLD, the same as above. Only role "none" stops a Kea, and
	// the control plane sends it only after a lookup that succeeded.
	if d, ok := res.GetDhcpOk(); ok && d != nil {
		b.desiredDHCP.Store(&desiredDHCP{
			role: d.GetRole(), digest: d.GetDigest(), haCertSHA256: d.GetHaCertSha256(),
			partnerRunning: d.PartnerRunning,
		})
	} else {
		b.desiredDHCP.Store((*desiredDHCP)(nil))
	}

	task, ok := res.GetTaskOk()
	if !ok || task == nil {
		return false, nil
	}

	spec := "{}"
	if raw, err := json.Marshal(task.GetSpec()); err == nil {
		spec = string(raw)
	}
	// Written before anything acts on it: a bee that dies between accepting and
	// starting still knows on restart that this task is its responsibility.
	if err := b.opts.Store.AcceptTask(ctx, store.Task{
		ID: task.GetId(), Kind: task.GetKind(), Spec: spec, Attempt: int(task.GetAttempt()),
	}); err != nil {
		return false, fmt.Errorf("accept task locally: %w", err)
	}
	return true, nil
}

func (b *Bee) shipLogs(ctx context.Context) error {
	lines, err := b.opts.Store.UnshippedLogs(ctx, b.opts.LogBatch)
	if err != nil || len(lines) == 0 {
		return err
	}

	byTask := map[string][]store.LogLine{}
	var order []string
	for _, l := range lines {
		if _, seen := byTask[l.TaskID]; !seen {
			order = append(order, l.TaskID)
		}
		byTask[l.TaskID] = append(byTask[l.TaskID], l)
	}

	for _, taskID := range order {
		batch := byTask[taskID]
		payload := make([]apiary.TaskLogLine, 0, len(batch))
		var highest int64
		for _, l := range batch {
			line := *apiary.NewTaskLogLine(l.Message, l.Seq)
			line.SetStream(l.Stream)
			line.SetLoggedAt(l.LoggedAt)
			payload = append(payload, line)
			if l.Seq > highest {
				highest = l.Seq
			}
		}
		body := *apiary.NewLogsRequestBody(payload)

		if _, _, err := b.opts.Client.FleetAPI.FleetBeeAppendLogs(ctx, taskID).
			LogsRequestBody(body).Execute(); err != nil {
			// Deliberately not marked shipped. The batch is resent, and the
			// server's (task_id, seq) uniqueness makes the resend a no-op — which
			// is what makes pessimism free here. Marking optimistically would
			// lose the tail of a failed rotation on any blip, precisely when the
			// log is the only evidence of what went wrong.
			return fmt.Errorf("ship logs for task %s: %w", taskID, err)
		}
		if err := b.opts.Store.MarkShipped(ctx, highest); err != nil {
			return err
		}
	}
	return b.opts.Store.PruneShipped(ctx, 5000)
}

func (b *Bee) reportTerminal(ctx context.Context) error {
	t, err := b.opts.Store.CurrentTask(ctx)
	if err != nil || t == nil || t.Reported {
		return err
	}
	if t.Status != store.TaskDone && t.Status != store.TaskFailed {
		return nil
	}

	status := "succeeded"
	if t.Status == store.TaskFailed {
		status = "failed"
	}
	body := *apiary.NewReportRequestBody(status)
	body.SetPhase(t.Phase)
	if t.Error != "" {
		body.SetError(t.Error)
	}
	if r := resultForReport(t.Result); r != nil {
		body.SetResult(r)
	}

	if _, _, err := b.opts.Client.FleetAPI.FleetBeeReportTask(ctx, t.ID).
		ReportRequestBody(body).Execute(); err != nil {
		return err
	}
	if err := b.opts.Store.MarkReported(ctx, t.ID); err != nil {
		return err
	}
	// Only once the outcome is acknowledged AND every line has shipped;
	// ClearTask enforces the second half.
	return b.opts.Store.ClearTask(ctx, t.ID)
}

func (b *Bee) executeLoop(ctx context.Context) {
	for {
		if ctx.Err() != nil {
			return
		}
		b.notify.executeAlive.Store(time.Now().UnixNano())
		t, err := b.opts.Store.CurrentTask(ctx)
		if err != nil {
			slog.ErrorContext(ctx, "could not read the local task", "error", err)
		}
		if t == nil || t.Status == store.TaskDone || t.Status == store.TaskFailed {
			if !sleep(ctx, time.Second) {
				return
			}
			continue
		}
		b.execute(ctx, *t)
	}
}

func (b *Bee) execute(ctx context.Context, t store.Task) {
	env := &Env{
		Logf: func(stream, format string, args ...any) {
			_ = b.opts.Store.AppendLog(ctx, t.ID, stream, fmt.Sprintf(format, args...))
		},
		Phase: func(phase string) { _ = b.opts.Store.SetPhase(ctx, t.ID, phase) },
		Declare: func(ctx context.Context, d time.Duration, reason string) error {
			// wait 0: the declaration must not be delayed behind a long poll.
			_, err := b.heartbeat(ctx, heartbeatOpts{unavailableFor: d, unavailableReason: reason})
			return err
		},
		SetResult: func(v any) {
			raw, err := json.Marshal(v)
			if err != nil {
				slog.ErrorContext(ctx, "could not record a task result", "task_id", t.ID, "error", err)
				return
			}
			// WithoutCancel: an executor often records its result in the same
			// breath as returning because the agent is stopping, and a write that
			// shared the cancelled context would lose exactly that result.
			if err := b.opts.Store.SetResult(context.WithoutCancel(ctx), t.ID, string(raw)); err != nil {
				slog.ErrorContext(ctx, "could not store a task result", "task_id", t.ID, "error", err)
			}
		},
	}

	exec, ok := b.executors[t.Kind]
	if !ok {
		env.Logf("agent", "no executor is registered for task kind %q", t.Kind)
		_ = b.opts.Store.Finish(ctx, t.ID, store.TaskFailed,
			fmt.Sprintf("this agent cannot perform %q; it may be older than the control plane", t.Kind))
		return
	}

	if err := b.opts.Store.MarkRunning(ctx, t.ID, "starting"); err != nil {
		slog.ErrorContext(ctx, "could not mark the task running", "error", err)
		return
	}
	env.Logf("agent", "starting %s (attempt %d)", t.Kind, t.Attempt)
	b.notify.Status("running %s", t.Kind)
	defer b.notify.Status("waiting for work")

	release := b.notify.holdExecuteAlive(ctx, executeHoldMax)
	err := runExecutor(ctx, exec, t, env)
	release()
	if err != nil {
		if errors.Is(err, context.Canceled) {
			// Shutting down, not failing. Leaving the task RUNNING locally means
			// a restarted bee resumes it rather than reporting a failure that
			// never happened.
			env.Logf("agent", "interrupted; will resume on restart")
			return
		}
		env.Logf("agent", "failed: %v", err)
		_ = b.opts.Store.Finish(ctx, t.ID, store.TaskFailed, err.Error())
		return
	}
	env.Logf("agent", "completed %s", t.Kind)
	_ = b.opts.Store.Finish(ctx, t.ID, store.TaskDone, "")
}

// Back withdraws a standing unavailability declaration. Called once at start-up:
// a bee that has come up after a declared reboot is, by definition, back.
//
// If this first attempt fails, the report is NOT lost: it stays pending and
// rides on every later heartbeat until one is accepted. It used to be a single
// attempt, so a host whose DNS was not answering yet stayed "expectedly absent"
// until its declaration ran out, with alerting suppressed the whole time.
func (b *Bee) Back(ctx context.Context) error {
	b.backPending.Store(true)
	_, err := b.heartbeat(ctx, heartbeatOpts{back: true})
	return err
}

func sleep(ctx context.Context, d time.Duration) bool {
	select {
	case <-ctx.Done():
		return false
	case <-time.After(d):
		return true
	}
}

// runExecutor runs one executor and turns a panic into a failed task.
//
// WITHOUT THIS, ONE BAD TASK TAKES THE HOST DOWN PERMANENTLY. A panic in an
// executor kills the process; systemd restarts it — Restart=always with no rate
// limit, deliberately — the agent collects the SAME task, and panics again. The
// host is then in a crash loop that no amount of waiting resolves, and the only
// evidence is a stack trace in the journal of a machine nobody is looking at.
//
// That is not hypothetical. A dist-upgrade task reached attempt 125 against a
// host whose Proxmox client was nil, panicking on every one, for hours.
//
// The blast radius is what makes it worth a recover: tasks are queued per bee,
// so a fleet-wide operation that panics takes down EVERY agent in the fleet the
// same way. A failed task is recoverable and visible; a fleet of crash-looping
// agents is neither.
//
// The panic is reported as the task's error, so it lands in the control plane
// where somebody will see it rather than in a journal where nobody will.
func runExecutor(ctx context.Context, exec Executor, t store.Task, env *Env) (err error) {
	defer func() {
		if r := recover(); r != nil {
			// The stack goes to the log, which is where a stack belongs; the task
			// carries the short form, because it is rendered beside the machine.
			slog.ErrorContext(ctx, "task executor panicked",
				"kind", t.Kind, "task_id", t.ID, "panic", r,
				"stack", string(debug.Stack()))
			err = fmt.Errorf("the agent panicked running %s: %v", t.Kind, r)
		}
	}()
	return exec(ctx, t, env)
}
