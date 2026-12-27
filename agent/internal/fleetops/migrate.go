package fleetops

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

// KindMigrateGuests moves guests between nodes of this host's cluster, for
// maintenance drain: off this node before it is upgraded ("out"), and back to
// where they came from afterwards ("return").
const KindMigrateGuests = "fleet.host.migrate-guests"

// Migrate modes.
const (
	MigrateOut    = "out"
	MigrateReturn = "return"
)

// Move outcomes, as reported in the task result.
const (
	MoveMoved   = "moved"
	MoveFailed  = "failed"
	MoveRefused = "refused"
	MoveAbsent  = "absent"
	// movePlanned is internal: placed, not yet moved. Never reported as final.
	movePlanned = "planned"
)

// MigrateSpec is the task's spec.
type MigrateSpec struct {
	Mode string `json:"mode"`
	// Targets are the node names guests may move to (mode out).
	Targets []string `json:"targets"`
	// Moves are explicit moves (mode return).
	Moves            []MoveRequest `json:"moves"`
	BwlimitMiB       int           `json:"bwlimit_mib"`
	MigrationNetwork string        `json:"migration_network"`
}

// MoveRequest is one explicit move: guest vmid to node.
type MoveRequest struct {
	VMID string `json:"vmid"`
	To   string `json:"to"`
}

// MoveResult is one guest's outcome.
type MoveResult struct {
	VMID   string `json:"vmid"`
	Name   string `json:"name,omitempty"`
	Type   string `json:"type,omitempty"`
	From   string `json:"from,omitempty"`
	To     string `json:"to,omitempty"`
	Status string `json:"status"`
	Reason string `json:"reason,omitempty"`
}

// MigrateResult is the task's structured result.
type MigrateResult struct {
	Moves []MoveResult `json:"moves"`
}

// MigrateGuests runs one migrate-guests task.
//
// THE PLAN COMES BEFORE ANY MOVE. A drain that moved half a node's guests and
// then found one it could not move would leave the node neither drained nor as
// it was, with the operator's maintenance window running. So mode out places
// every guest first, and if any guest cannot move — locked, passthrough, a local
// ISO, a running container, no room on any allowed target — it reports all of
// them and moves NOTHING.
//
// Moves are then made one at a time, each re-checked against the target's
// capacity as it is just before the move (earlier moves, and anything else
// running on the cluster, have changed it), and each verified on the target
// afterwards. Mode out stops at the first failure. Mode return does not: a guest
// that cannot go home stays where it is, running, and the rest still go.
//
// Survives the agent restarting: each migration runs as a detached step keyed by
// task and vmid, and the plan and its progress are kept in a file beside the
// step records, so a restarted agent re-attaches instead of moving anything
// twice — and a guest it finds already on its target counts as moved.
func MigrateGuests(ctx context.Context, d Deps, e *Env, rawSpec string) error {
	var spec MigrateSpec
	if err := json.Unmarshal([]byte(orEmptyJSON(rawSpec)), &spec); err != nil {
		return fmt.Errorf("invalid spec: %w", err)
	}
	if d.Runner == nil {
		return errors.New("migrate guests: no command runner")
	}
	det, err := detachedFor(d, e)
	if err != nil {
		return err
	}
	pv := pve{r: d.Runner}
	self, err := pv.localNode(ctx)
	if err != nil {
		return fmt.Errorf("migrate guests: %w", err)
	}
	m := &migrator{d: d, e: e, det: det, pv: pv, self: self, spec: spec,
		progressPath: progressPath(d, e)}

	switch spec.Mode {
	case MigrateOut:
		if len(spec.Targets) == 0 {
			return errors.New("migrate guests: mode out needs at least one target node")
		}
		return m.out(ctx)
	case MigrateReturn:
		return m.back(ctx)
	default:
		return fmt.Errorf("migrate guests: unknown mode %q (want %q or %q)", spec.Mode, MigrateOut, MigrateReturn)
	}
}

type migrator struct {
	d            Deps
	e            *Env
	det          DetachedRunner
	pv           pve
	self         string
	spec         MigrateSpec
	progressPath string
	moves        []MoveResult
}

func (m *migrator) report() {
	m.e.setResult(MigrateResult{Moves: append([]MoveResult(nil), m.moves...)})
	m.save()
}

// settle marks every guest still only planned as refused, with why, so a final
// result carries only the reported statuses (moved, failed, refused, absent).
func (m *migrator) settle(why string) {
	for i := range m.moves {
		if m.moves[i].Status == movePlanned {
			m.moves[i].Status, m.moves[i].Reason = MoveRefused, why
		}
	}
}

func (m *migrator) out(ctx context.Context) error {
	if saved, ok := m.load(); ok {
		m.e.Logf("agent", "resuming a drain already planned: %d guest(s)", len(saved))
		m.moves = saved
	} else {
		m.e.Phase("planning")
		plan, refused, err := m.plan(ctx)
		if err != nil {
			return fmt.Errorf("migrate guests: plan: %w", err)
		}
		if refused {
			m.moves = plan
			m.settle("not moved: other guests on " + m.self + " cannot move, so nothing does")
			m.report()
			n := 0
			for _, mv := range plan {
				if mv.Status == MoveRefused {
					n++
				}
			}
			return fmt.Errorf("migrate guests: %d guest(s) cannot be moved off %s, so nothing was "+
				"moved: %s", n, m.self, refusalSummary(plan))
		}
		m.moves = plan
		m.report()
		if len(plan) == 0 {
			m.e.Logf("agent", "no guests on %s; nothing to move", m.self)
			return nil
		}
	}

	m.e.Phase("migrating")
	for i := range m.moves {
		mv := &m.moves[i]
		if mv.Status == MoveMoved {
			continue
		}
		if err := m.move(ctx, mv); err != nil {
			if ctx.Err() != nil {
				m.save()
				return ctx.Err()
			}
			mv.Status, mv.Reason = MoveFailed, err.Error()
			m.settle("not attempted: the drain stopped at " + mv.VMID)
			m.report()
			done := 0
			for _, x := range m.moves {
				if x.Status == MoveMoved {
					done++
				}
			}
			return fmt.Errorf("migrate guests: stopped at %s %s after %d of %d moved: %w",
				mv.Type, mv.VMID, done, len(m.moves), err)
		}
		mv.Status, mv.Reason = MoveMoved, ""
		m.report()
	}
	m.e.Logf("agent", "drained %s: %d guest(s) moved", m.self, len(m.moves))
	return nil
}

func (m *migrator) back(ctx context.Context) error {
	m.e.Phase("returning")
	if saved, ok := m.load(); ok {
		m.moves = saved
	} else {
		here, err := m.pv.guests(ctx, m.self)
		if err != nil {
			return fmt.Errorf("migrate guests: list guests on %s: %w", m.self, err)
		}
		byID := map[string]guestInfo{}
		for _, g := range here {
			byID[g.VMID] = g
		}
		for _, req := range m.spec.Moves {
			g, ok := byID[req.VMID]
			if !ok {
				m.moves = append(m.moves, MoveResult{VMID: req.VMID, From: m.self, To: req.To,
					Status: MoveAbsent, Reason: "not on " + m.self})
				continue
			}
			m.moves = append(m.moves, MoveResult{VMID: g.VMID, Name: g.Name, Type: g.Type,
				From: m.self, To: req.To, Status: movePlanned})
		}
		m.report()
	}
	failed := 0
	for i := range m.moves {
		mv := &m.moves[i]
		if mv.Status != movePlanned {
			continue
		}
		if err := m.move(ctx, mv); err != nil {
			if ctx.Err() != nil {
				m.save()
				return ctx.Err()
			}
			// Left where it is, running, and the rest still go home.
			mv.Status, mv.Reason = MoveFailed, err.Error()
			failed++
			m.e.Logf("agent", "%s %s could not go back to %s and stays on %s: %v",
				mv.Type, mv.VMID, mv.To, m.self, err)
			m.report()
			continue
		}
		mv.Status, mv.Reason = MoveMoved, ""
		m.report()
	}
	if failed > 0 {
		m.e.Logf("agent", "%d guest(s) could not be returned; they are still running here", failed)
	}
	m.report()
	return nil
}

// move migrates one guest to mv.To, re-checking capacity first and verifying
// the guest on the target afterwards. A guest already on its target (a resumed
// task whose migration finished while the agent was down) counts as moved.
func (m *migrator) move(ctx context.Context, mv *MoveResult) error {
	if status, err := m.pv.statusOn(ctx, mv.To, mv.Type, mv.VMID); err == nil && status != "" {
		m.e.Logf("agent", "%s %s is already on %s", mv.Type, mv.VMID, mv.To)
		return nil
	}
	g, err := m.pv.guest(ctx, m.self, mv.Type, mv.VMID)
	if err != nil {
		return fmt.Errorf("read %s %s on %s: %w", mv.Type, mv.VMID, m.self, err)
	}
	t, err := m.pv.target(ctx, mv.To)
	if err != nil {
		return fmt.Errorf("read target %s: %w", mv.To, err)
	}
	if why := t.fits(g); why != "" {
		return fmt.Errorf("%s no longer fits on %s: %s", mv.VMID, mv.To, why)
	}

	name, args := migrateCommand(g, mv.To, m.spec)
	m.e.Logf("agent", "migrating %s %s (%s, %s) to %s", g.Type, g.VMID, g.Name, g.Status, mv.To)
	key := m.e.TaskID + "-migrate-" + g.VMID
	if err := runStep(ctx, m.det, m.e, key, false, name, args...); err != nil {
		return fmt.Errorf("%s migrate: %w", name, err)
	}
	got, err := m.pv.statusOn(ctx, mv.To, g.Type, g.VMID)
	if err != nil {
		return fmt.Errorf("could not confirm %s %s on %s: %w", g.Type, g.VMID, mv.To, err)
	}
	if got != g.Status {
		return fmt.Errorf("expected %s %s %s on %s, found %q", g.Type, g.VMID, g.Status, mv.To, got)
	}
	m.e.Logf("agent", "%s %s is %s on %s", g.Type, g.VMID, got, mv.To)
	return nil
}

// plan places every guest on this node, or refuses. refused is true when any
// guest cannot move; the returned list then carries every guest, the refused
// ones with their reasons.
func (m *migrator) plan(ctx context.Context) ([]MoveResult, bool, error) {
	guests, err := m.pv.guests(ctx, m.self)
	if err != nil {
		return nil, false, fmt.Errorf("list guests on %s: %w", m.self, err)
	}
	online, err := m.pv.onlineNodes(ctx)
	if err != nil {
		return nil, false, err
	}
	targets := map[string]*targetInfo{}
	for _, name := range m.spec.Targets {
		if name == m.self {
			continue
		}
		if !online[name] {
			m.e.Logf("agent", "target %s is not online in this cluster; not using it", name)
			continue
		}
		t, err := m.pv.target(ctx, name)
		if err != nil {
			return nil, false, fmt.Errorf("read target %s: %w", name, err)
		}
		targets[name] = t
	}

	refused := false
	out := make([]MoveResult, 0, len(guests))
	for _, base := range guests {
		g, err := m.pv.guest(ctx, m.self, base.Type, base.VMID)
		if err != nil {
			return nil, false, fmt.Errorf("read %s %s: %w", base.Type, base.VMID, err)
		}
		mv := MoveResult{VMID: g.VMID, Name: g.Name, Type: g.Type, From: m.self}
		if why := g.unmovable(); why != "" {
			mv.Status, mv.Reason = MoveRefused, why
			refused = true
			out = append(out, mv)
			continue
		}
		best, reasons := pickTarget(g, targets)
		if best == "" {
			mv.Status = MoveRefused
			if len(targets) == 0 {
				mv.Reason = "no allowed target is online"
			} else {
				mv.Reason = "no allowed target has room: " + strings.Join(reasons, "; ")
			}
			refused = true
			out = append(out, mv)
			continue
		}
		targets[best].take(g)
		mv.To, mv.Status = best, movePlanned
		m.e.Logf("agent", "plan: %s %s (%s) to %s", g.Type, g.VMID, g.Name, best)
		out = append(out, mv)
	}
	return out, refused, nil
}

// pickTarget chooses the allowed target with the most free memory that the
// guest fits on. Ties break by name so the plan is deterministic.
func pickTarget(g guestInfo, targets map[string]*targetInfo) (string, []string) {
	names := make([]string, 0, len(targets))
	for n := range targets {
		names = append(names, n)
	}
	sort.Strings(names)
	best, bestFree := "", int64(-1)
	var reasons []string
	for _, n := range names {
		t := targets[n]
		if why := t.fits(g); why != "" {
			reasons = append(reasons, n+": "+why)
			continue
		}
		if t.freeMem > bestFree {
			best, bestFree = n, t.freeMem
		}
	}
	return best, reasons
}

func refusalSummary(moves []MoveResult) string {
	var parts []string
	for _, mv := range moves {
		if mv.Status == MoveRefused {
			parts = append(parts, fmt.Sprintf("%s %s (%s): %s", mv.Type, mv.VMID, mv.Name, mv.Reason))
		}
	}
	return strings.Join(parts, "; ")
}

func migrateCommand(g guestInfo, target string, spec MigrateSpec) (string, []string) {
	if g.Type == "lxc" {
		// Only a stopped container reaches here; unmovable() refuses a running one.
		args := []string{"migrate", g.VMID, target}
		if spec.BwlimitMiB > 0 {
			args = append(args, "--bwlimit", strconv.Itoa(spec.BwlimitMiB*1024))
		}
		return "pct", args
	}
	args := []string{"migrate", g.VMID, target, "--with-local-disks", "1"}
	if g.Status == "running" {
		args = append(args, "--online", "1")
	}
	if spec.BwlimitMiB > 0 {
		args = append(args, "--bwlimit", strconv.Itoa(spec.BwlimitMiB*1024))
	}
	if spec.MigrationNetwork != "" {
		args = append(args, "--migration_network", spec.MigrationNetwork)
	}
	return "qm", args
}

// ---------------------------------------------------------------- progress

func progressPath(d Deps, e *Env) string {
	if d.StateDir == "" || e.TaskID == "" {
		return ""
	}
	return filepath.Join(d.StateDir, e.TaskID+"-migrate.json")
}

func (m *migrator) save() {
	if m.progressPath == "" {
		return
	}
	raw, err := json.Marshal(m.moves)
	if err != nil {
		return
	}
	tmp := m.progressPath + ".tmp"
	if err := os.WriteFile(tmp, raw, 0o600); err != nil {
		m.e.Logf("agent", "could not record drain progress: %v", err)
		return
	}
	if err := os.Rename(tmp, m.progressPath); err != nil {
		m.e.Logf("agent", "could not record drain progress: %v", err)
	}
}

func (m *migrator) load() ([]MoveResult, bool) {
	if m.progressPath == "" {
		return nil, false
	}
	raw, err := os.ReadFile(m.progressPath)
	if err != nil {
		return nil, false
	}
	var moves []MoveResult
	if json.Unmarshal(raw, &moves) != nil {
		return nil, false
	}
	return moves, true
}

// ---------------------------------------------------------------- guests

type guestInfo struct {
	VMID   string
	Name   string
	Type   string // qemu | lxc
	Status string // running | stopped
	Memory int64  // bytes, as configured
	Lock   string
	Config map[string]string
	// Disks is bytes per storage.
	Disks map[string]int64
}

var (
	qemuDiskKey   = regexp.MustCompile(`^(ide|sata|scsi|virtio|efidisk|tpmstate)\d+$`)
	lxcDiskKey    = regexp.MustCompile(`^(rootfs|mp\d+)$`)
	passthroughRe = regexp.MustCompile(`^(hostpci|usb|serial|parallel)\d+$`)
	sizeRe        = regexp.MustCompile(`size=(\d+(?:\.\d+)?)([KMGT]?)`)
)

// unmovable says why a guest cannot be live-migrated, or "" if it can.
func (g guestInfo) unmovable() string {
	if g.Lock != "" {
		return "it is locked (" + g.Lock + ")"
	}
	if g.Type == "lxc" && g.Status == "running" {
		return "a running container can only move with a restart"
	}
	keys := make([]string, 0, len(g.Config))
	for k := range g.Config {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		v := g.Config[k]
		if passthroughRe.MatchString(k) && !strings.Contains(v, "socket") && !strings.Contains(v, "spice") {
			return "it uses a host device, which cannot be migrated (" + k + ": " + v + ")"
		}
		if qemuDiskKey.MatchString(k) && strings.Contains(v, "media=cdrom") &&
			strings.Contains(v, "iso/") {
			return "it has a local ISO mounted; eject it first (" + k + ": " + v + ")"
		}
	}
	return ""
}

func parseDisks(typ string, cfg map[string]string) map[string]int64 {
	out := map[string]int64{}
	for k, v := range cfg {
		isDisk := (typ == "qemu" && qemuDiskKey.MatchString(k)) || (typ == "lxc" && lxcDiskKey.MatchString(k))
		if !isDisk || strings.Contains(v, "media=cdrom") {
			continue
		}
		storage, _, ok := strings.Cut(v, ":")
		if !ok || storage == "" || storage == "none" {
			continue
		}
		mm := sizeRe.FindStringSubmatch(v)
		if mm == nil {
			continue
		}
		n, err := strconv.ParseFloat(mm[1], 64)
		if err != nil {
			continue
		}
		unit := map[string]float64{"": 1, "K": 1 << 10, "M": 1 << 20, "G": 1 << 30, "T": 1 << 40}[mm[2]]
		out[storage] += int64(n * unit)
	}
	return out
}

// ---------------------------------------------------------------- targets

type targetInfo struct {
	name    string
	freeMem int64
	// storages: name → available bytes, for active storages that hold the
	// content each guest type needs.
	images  map[string]int64
	rootdir map[string]int64
}

// fits says why g would not fit on t, or "" if it does.
func (t *targetInfo) fits(g guestInfo) string {
	if g.Status == "running" && g.Memory > t.freeMem {
		return fmt.Sprintf("needs %s of RAM, %s free", gib(g.Memory), gib(t.freeMem))
	}
	pool := t.images
	if g.Type == "lxc" {
		pool = t.rootdir
	}
	for storage, size := range g.Disks {
		avail, ok := pool[storage]
		if !ok {
			return "storage " + storage + " does not exist there"
		}
		if size > avail {
			return fmt.Sprintf("needs %s on %s, %s free", gib(size), storage, gib(avail))
		}
	}
	return ""
}

// take reserves g's resources on t, so later placements see what is left.
func (t *targetInfo) take(g guestInfo) {
	if g.Status == "running" {
		t.freeMem -= g.Memory
	}
	pool := t.images
	if g.Type == "lxc" {
		pool = t.rootdir
	}
	for storage, size := range g.Disks {
		pool[storage] -= size
	}
}

func gib(b int64) string { return fmt.Sprintf("%.1f GiB", float64(b)/float64(1<<30)) }

// ---------------------------------------------------------------- pvesh

type pve struct{ r Runner }

// get runs `pvesh get PATH --output-format json` and decodes stdout into out.
func (p pve) get(ctx context.Context, out any, path string, extra ...string) error {
	var b strings.Builder
	args := append([]string{"get", path}, extra...)
	args = append(args, "--output-format", "json")
	err := p.r.Run(ctx, func(stream, format string, a ...any) {
		if stream == "stdout" {
			fmt.Fprintf(&b, format, a...)
			b.WriteByte('\n')
		}
	}, "pvesh", args...)
	if err != nil {
		return fmt.Errorf("pvesh get %s: %w", path, err)
	}
	if err := json.Unmarshal([]byte(b.String()), out); err != nil {
		return fmt.Errorf("pvesh get %s: unreadable answer: %w", path, err)
	}
	return nil
}

type clusterEntry struct {
	Type   string `json:"type"`
	Name   string `json:"name"`
	Local  int    `json:"local"`
	Online int    `json:"online"`
}

func (p pve) localNode(ctx context.Context) (string, error) {
	var entries []clusterEntry
	if err := p.get(ctx, &entries, "/cluster/status"); err != nil {
		return "", err
	}
	for _, e := range entries {
		if e.Type == "node" && e.Local == 1 {
			return e.Name, nil
		}
	}
	return "", errors.New("this host is not a node in /cluster/status")
}

func (p pve) onlineNodes(ctx context.Context) (map[string]bool, error) {
	var entries []clusterEntry
	if err := p.get(ctx, &entries, "/cluster/status"); err != nil {
		return nil, err
	}
	out := map[string]bool{}
	for _, e := range entries {
		if e.Type == "node" && e.Online == 1 {
			out[e.Name] = true
		}
	}
	return out, nil
}

type guestListEntry struct {
	VMID   json.Number `json:"vmid"`
	Name   string      `json:"name"`
	Status string      `json:"status"`
}

// guests lists every qemu and lxc guest on node, ordered by vmid.
func (p pve) guests(ctx context.Context, node string) ([]guestInfo, error) {
	var out []guestInfo
	for _, typ := range []string{"qemu", "lxc"} {
		var list []guestListEntry
		if err := p.get(ctx, &list, "/nodes/"+node+"/"+typ); err != nil {
			return nil, err
		}
		for _, g := range list {
			out = append(out, guestInfo{VMID: g.VMID.String(), Name: g.Name, Type: typ, Status: g.Status})
		}
	}
	sort.Slice(out, func(i, j int) bool {
		a, _ := strconv.Atoi(out[i].VMID)
		b, _ := strconv.Atoi(out[j].VMID)
		return a < b
	})
	return out, nil
}

// guest reads one guest's status and configuration on node.
func (p pve) guest(ctx context.Context, node, typ, vmid string) (guestInfo, error) {
	g := guestInfo{VMID: vmid, Type: typ}
	var cur struct {
		Status string `json:"status"`
		Name   string `json:"name"`
	}
	if err := p.get(ctx, &cur, "/nodes/"+node+"/"+typ+"/"+vmid+"/status/current"); err != nil {
		return g, err
	}
	g.Status, g.Name = cur.Status, cur.Name
	var raw map[string]any
	if err := p.get(ctx, &raw, "/nodes/"+node+"/"+typ+"/"+vmid+"/config"); err != nil {
		return g, err
	}
	g.Config = map[string]string{}
	for k, v := range raw {
		g.Config[k] = fmt.Sprint(v)
	}
	g.Lock = g.Config["lock"]
	if g.Name == "" {
		g.Name = g.Config["name"]
		if g.Name == "" {
			g.Name = g.Config["hostname"]
		}
	}
	mem := int64(512)
	if s, ok := g.Config["memory"]; ok {
		if n, err := strconv.ParseInt(s, 10, 64); err == nil {
			mem = n
		}
	}
	g.Memory = mem << 20
	g.Disks = parseDisks(typ, g.Config)
	return g, nil
}

// statusOn is a guest's status on node, or an error if it is not there.
func (p pve) statusOn(ctx context.Context, node, typ, vmid string) (string, error) {
	var cur struct {
		Status string `json:"status"`
	}
	if err := p.get(ctx, &cur, "/nodes/"+node+"/"+typ+"/"+vmid+"/status/current"); err != nil {
		return "", err
	}
	return cur.Status, nil
}

type storageEntry struct {
	Storage string `json:"storage"`
	Avail   int64  `json:"avail"`
	Active  int    `json:"active"`
	Content string `json:"content"`
}

// target reads a node's free memory and its active storages.
func (p pve) target(ctx context.Context, node string) (*targetInfo, error) {
	var st struct {
		Memory struct {
			Free int64 `json:"free"`
		} `json:"memory"`
	}
	if err := p.get(ctx, &st, "/nodes/"+node+"/status"); err != nil {
		return nil, err
	}
	var storages []storageEntry
	if err := p.get(ctx, &storages, "/nodes/"+node+"/storage"); err != nil {
		return nil, err
	}
	t := &targetInfo{name: node, freeMem: st.Memory.Free, images: map[string]int64{}, rootdir: map[string]int64{}}
	for _, s := range storages {
		if s.Active != 1 {
			continue
		}
		for _, c := range strings.Split(s.Content, ",") {
			switch strings.TrimSpace(c) {
			case "images":
				t.images[s.Storage] = s.Avail
			case "rootdir":
				t.rootdir[s.Storage] = s.Avail
			}
		}
	}
	return t, nil
}
