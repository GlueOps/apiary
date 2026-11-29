package fleetops

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const gibB = int64(1 << 30)

// fakeGuest is one guest in the fake cluster.
type fakeGuest struct {
	node, typ, name, status string
	config                  map[string]any
}

// fakePVE answers pvesh, qm and pct the way a cluster would, from in-memory
// state. qm/pct migrate moves the guest; hooks let a test fail a migration,
// change capacity in between, or report the wrong state afterwards.
type fakePVE struct {
	self     string
	online   map[string]bool
	freeMem  map[string]int64
	storage  map[string][]storageEntry
	guests   map[string]*fakeGuest // vmid → guest
	migrated []string              // "qm migrate 101 hv02 ..." in order

	failMigrate    map[string]bool // vmid → the migrate command fails
	afterMigrate   func(vmid string)
	statusAfterFor map[string]string // vmid → status reported on the target after moving
}

func newFakePVE() *fakePVE {
	f := &fakePVE{
		self:   "hv01",
		online: map[string]bool{"hv01": true, "hv02": true, "hv03": true},
		freeMem: map[string]int64{
			"hv01": 4 * gibB, "hv02": 10 * gibB, "hv03": 8 * gibB,
		},
		storage:        map[string][]storageEntry{},
		guests:         map[string]*fakeGuest{},
		failMigrate:    map[string]bool{},
		statusAfterFor: map[string]string{},
	}
	for _, n := range []string{"hv01", "hv02", "hv03"} {
		f.storage[n] = []storageEntry{
			{Storage: "local-lvm", Avail: 500 * gibB, Active: 1, Content: "images,rootdir"},
		}
	}
	return f
}

func (f *fakePVE) addVM(vmid, name, status string, memMiB int, extra map[string]any) {
	cfg := map[string]any{"name": name, "memory": memMiB, "scsi0": "local-lvm:vm-" + vmid + "-disk-0,size=32G"}
	for k, v := range extra {
		cfg[k] = v
	}
	f.guests[vmid] = &fakeGuest{node: f.self, typ: "qemu", name: name, status: status, config: cfg}
}

func (f *fakePVE) addCT(vmid, name, status string) {
	f.guests[vmid] = &fakeGuest{node: f.self, typ: "lxc", name: name, status: status,
		config: map[string]any{"hostname": name, "memory": 512, "rootfs": "local-lvm:subvol-" + vmid + "-disk-0,size=8G"}}
}

func (f *fakePVE) emit(log func(string, string, ...any), v any) error {
	raw, _ := json.Marshal(v)
	log("stdout", "%s", raw)
	return nil
}

func (f *fakePVE) Run(_ context.Context, log func(string, string, ...any), name string, args ...string) error {
	switch name {
	case "pvesh":
		path := args[1]
		parts := strings.Split(strings.Trim(path, "/"), "/")
		switch {
		case path == "/cluster/status":
			var out []clusterEntry
			for n, on := range f.online {
				e := clusterEntry{Type: "node", Name: n}
				if on {
					e.Online = 1
				}
				if n == f.self {
					e.Local = 1
				}
				out = append(out, e)
			}
			return f.emit(log, out)
		case len(parts) == 3 && parts[0] == "nodes" && parts[2] == "status":
			return f.emit(log, map[string]any{"memory": map[string]any{"free": f.freeMem[parts[1]]}})
		case len(parts) == 3 && parts[0] == "nodes" && parts[2] == "storage":
			return f.emit(log, f.storage[parts[1]])
		case len(parts) == 3 && parts[0] == "nodes" && (parts[2] == "qemu" || parts[2] == "lxc"):
			var out []map[string]any
			for id, g := range f.guests {
				if g.node == parts[1] && g.typ == parts[2] {
					out = append(out, map[string]any{"vmid": json.Number(id), "name": g.name, "status": g.status})
				}
			}
			return f.emit(log, out)
		case len(parts) >= 5 && parts[0] == "nodes":
			g := f.guests[parts[3]]
			if g == nil || g.node != parts[1] || g.typ != parts[2] {
				return errors.New("500 Configuration file does not exist")
			}
			if parts[4] == "config" {
				return f.emit(log, g.config)
			}
			return f.emit(log, map[string]any{"status": g.status, "name": g.name})
		}
		return errors.New("fake pvesh: unexpected path " + path)
	case "qm", "pct":
		if len(args) < 3 || args[0] != "migrate" {
			return errors.New("fake: unexpected " + name)
		}
		vmid, target := args[1], args[2]
		f.migrated = append(f.migrated, name+" "+strings.Join(args, " "))
		if f.failMigrate[vmid] {
			return errors.New("migration aborted")
		}
		g := f.guests[vmid]
		g.node = target
		if s, ok := f.statusAfterFor[vmid]; ok {
			g.status = s
		}
		if f.afterMigrate != nil {
			f.afterMigrate(vmid)
		}
		return nil
	}
	return errors.New("fake: unexpected command " + name)
}

type migrateEnv struct {
	*Env
	result MigrateResult
	set    int
}

func newMigrateEnv() *migrateEnv {
	m := &migrateEnv{}
	m.Env = &Env{
		TaskID: "task-9",
		Logf:   func(string, string, ...any) {},
		Phase:  func(string) {},
		SetResult: func(v any) {
			raw, _ := json.Marshal(v)
			_ = json.Unmarshal(raw, &m.result)
			m.set++
		},
	}
	return m
}

func (m *migrateEnv) move(vmid string) MoveResult {
	for _, mv := range m.result.Moves {
		if mv.VMID == vmid {
			return mv
		}
	}
	return MoveResult{}
}

func runMigrate(t *testing.T, f *fakePVE, env *migrateEnv, stateDir string, spec MigrateSpec) error {
	t.Helper()
	raw, _ := json.Marshal(spec)
	return MigrateGuests(context.Background(), Deps{Runner: f, StateDir: stateDir}, env.Env, string(raw))
}

var outToBoth = MigrateSpec{Mode: MigrateOut, Targets: []string{"hv02", "hv03"}}

// THE RULE THE DRAIN RESTS ON: if any guest cannot move, nothing moves.
func TestMigrateOutRefusesBeforeMovingAnything(t *testing.T) {
	f := newFakePVE()
	f.addVM("100", "fine", "running", 2048, nil)
	f.addVM("101", "gpu", "running", 2048, map[string]any{"hostpci0": "0000:01:00.0"})
	f.addCT("102", "ct-running", "running")
	f.addVM("103", "tank", "stopped", 2048, map[string]any{"scsi1": "tank:vm-103-disk-1,size=10G"})
	f.addVM("104", "huge", "running", 64*1024, nil)
	f.addVM("105", "iso", "stopped", 1024, map[string]any{"ide2": "local:iso/debian.iso,media=cdrom"})
	f.addVM("106", "locked", "stopped", 1024, map[string]any{"lock": "backup"})
	env := newMigrateEnv()

	err := runMigrate(t, f, env, "", outToBoth)
	if err == nil {
		t.Fatal("a drain with unmovable guests reported success")
	}
	if len(f.migrated) != 0 {
		t.Fatalf("moved guests although the plan was refused: %v", f.migrated)
	}
	want := map[string]string{
		"101": "host device", "102": "running container", "103": "storage tank does not exist",
		"104": "needs 64.0 GiB of RAM", "105": "local ISO", "106": "locked",
	}
	for vmid, why := range want {
		mv := env.move(vmid)
		if mv.Status != MoveRefused || !strings.Contains(mv.Reason, why) {
			t.Errorf("%s: %s %q, want refused mentioning %q", vmid, mv.Status, mv.Reason, why)
		}
	}
	if mv := env.move("100"); mv.Status != MoveRefused || !strings.Contains(mv.Reason, "nothing does") {
		t.Errorf("the movable guest: %s %q, want refused because the others cannot move", mv.Status, mv.Reason)
	}
}

// Placement takes the most free memory, and subtracts as it assigns, so the
// second guest sees what the first left.
func TestMigrateOutPlacesOnMostFreeAndSubtracts(t *testing.T) {
	f := newFakePVE()
	f.addVM("100", "big", "running", 4096, nil)  // 4 GiB: hv02 (10) → hv02 left 6
	f.addVM("101", "mid", "running", 3072, nil)  // 3 GiB: hv03 (8) beats hv02 (6)
	f.addVM("102", "off", "stopped", 32768, nil) // stopped: memory not needed; hv03 5 vs hv02 6 → hv02
	env := newMigrateEnv()

	if err := runMigrate(t, f, env, "", outToBoth); err != nil {
		t.Fatalf("drain: %v", err)
	}
	for vmid, to := range map[string]string{"100": "hv02", "101": "hv03", "102": "hv02"} {
		if mv := env.move(vmid); mv.Status != MoveMoved || mv.To != to || mv.From != "hv01" {
			t.Errorf("%s: %+v, want moved hv01→%s", vmid, mv, to)
		}
	}
	if len(f.migrated) != 3 {
		t.Fatalf("migrations: %v", f.migrated)
	}
	if !strings.Contains(f.migrated[0], "qm migrate 100 hv02 --with-local-disks 1 --online 1") {
		t.Errorf("a running VM must move online with its local disks: %s", f.migrated[0])
	}
	if strings.Contains(f.migrated[2], "--online") {
		t.Errorf("a stopped VM moved online: %s", f.migrated[2])
	}
}

// Capacity is checked again just before each move: something else may have
// taken the room the plan counted on.
func TestMigrateOutRechecksCapacityBeforeEachMove(t *testing.T) {
	f := newFakePVE()
	f.addVM("100", "a", "running", 4096, nil) // → hv02
	f.addVM("101", "b", "running", 3072, nil) // → hv03
	f.afterMigrate = func(vmid string) {
		if vmid == "100" {
			f.freeMem["hv03"] = 1 * gibB // somebody else filled hv03 meanwhile
		}
	}
	env := newMigrateEnv()

	err := runMigrate(t, f, env, "", outToBoth)
	if err == nil {
		t.Fatal("moved onto a target that no longer had room")
	}
	if len(f.migrated) != 1 {
		t.Fatalf("migrations: %v", f.migrated)
	}
	if mv := env.move("101"); mv.Status != MoveFailed || !strings.Contains(mv.Reason, "no longer fits") {
		t.Fatalf("101: %+v", mv)
	}
	if mv := env.move("100"); mv.Status != MoveMoved {
		t.Fatalf("100 was moved before the failure and must say so: %+v", mv)
	}
}

func TestMigrateOutStopsAtTheFirstFailure(t *testing.T) {
	f := newFakePVE()
	f.addVM("100", "a", "running", 1024, nil)
	f.addVM("101", "b", "running", 1024, nil)
	f.failMigrate["100"] = true
	env := newMigrateEnv()

	if err := runMigrate(t, f, env, "", outToBoth); err == nil {
		t.Fatal("a failed migration reported success")
	}
	if len(f.migrated) != 1 {
		t.Fatalf("carried on after a failure: %v", f.migrated)
	}
	if mv := env.move("100"); mv.Status != MoveFailed {
		t.Fatalf("100: %+v", mv)
	}
	if mv := env.move("101"); mv.Status != MoveRefused || !strings.Contains(mv.Reason, "not attempted") {
		t.Fatalf("101: %+v, want refused as not attempted", mv)
	}
}

// A guest that arrives in a different state than it left (running → stopped)
// is a failed move, not a moved one.
func TestMigrateOutVerifiesTheGuestOnTheTarget(t *testing.T) {
	f := newFakePVE()
	f.addVM("100", "a", "running", 1024, nil)
	f.statusAfterFor["100"] = "stopped"
	env := newMigrateEnv()

	if err := runMigrate(t, f, env, "", outToBoth); err == nil {
		t.Fatal("a guest that came up stopped counted as moved")
	}
	if mv := env.move("100"); mv.Status != MoveFailed || !strings.Contains(mv.Reason, "found \"stopped\"") {
		t.Fatalf("100: %+v", mv)
	}
}

func TestMigrateOutWithNoGuestsDoesNothing(t *testing.T) {
	f := newFakePVE()
	env := newMigrateEnv()
	if err := runMigrate(t, f, env, "", outToBoth); err != nil {
		t.Fatalf("an empty node: %v", err)
	}
	if len(env.result.Moves) != 0 || env.set == 0 {
		t.Fatalf("want an empty result recorded, got %+v (set %d)", env.result, env.set)
	}
}

// Going home: a guest that cannot go back stays where it is, running, and the
// rest still go. The task succeeds; the result says which did not.
func TestMigrateReturnCarriesOnPastAFailure(t *testing.T) {
	f := newFakePVE()
	f.addVM("100", "a", "running", 1024, nil)
	f.addVM("101", "b", "running", 1024, nil)
	f.failMigrate["100"] = true
	env := newMigrateEnv()

	err := runMigrate(t, f, env, "", MigrateSpec{Mode: MigrateReturn, Moves: []MoveRequest{
		{VMID: "100", To: "hv02"}, {VMID: "101", To: "hv03"}, {VMID: "999", To: "hv02"},
	}})
	if err != nil {
		t.Fatalf("a failed return failed the task: %v", err)
	}
	if mv := env.move("100"); mv.Status != MoveFailed || f.guests["100"].node != "hv01" {
		t.Errorf("100: %+v on %s, want failed and still here", mv, f.guests["100"].node)
	}
	if mv := env.move("101"); mv.Status != MoveMoved || f.guests["101"].node != "hv03" {
		t.Errorf("101: %+v, want moved to hv03", mv)
	}
	if mv := env.move("999"); mv.Status != MoveAbsent {
		t.Errorf("999: %+v, want absent", mv)
	}
}

// After an agent restart mid-drain the plan is read back, and a guest whose
// migration finished while the agent was down counts as moved without moving
// again.
func TestMigrateOutResumesWithoutMovingAnythingTwice(t *testing.T) {
	f := newFakePVE()
	f.addVM("100", "a", "running", 1024, nil)
	f.addVM("101", "b", "running", 1024, nil)
	f.guests["100"].node = "hv02" // its migration completed while the agent was down
	dir := t.TempDir()
	env := newMigrateEnv()
	saved, _ := json.Marshal([]MoveResult{
		{VMID: "100", Name: "a", Type: "qemu", From: "hv01", To: "hv02", Status: movePlanned},
		{VMID: "101", Name: "b", Type: "qemu", From: "hv01", To: "hv03", Status: movePlanned},
	})
	if err := os.WriteFile(filepath.Join(dir, env.TaskID+"-migrate.json"), saved, 0o600); err != nil {
		t.Fatal(err)
	}

	if err := runMigrate(t, f, env, dir, outToBoth); err != nil {
		t.Fatalf("resume: %v", err)
	}
	if len(f.migrated) != 1 || !strings.Contains(f.migrated[0], "migrate 101 hv03") {
		t.Fatalf("migrations on resume: %v", f.migrated)
	}
	if env.move("100").Status != MoveMoved || env.move("101").Status != MoveMoved {
		t.Fatalf("result: %+v", env.result)
	}
}

func TestMigrateRejectsABadSpec(t *testing.T) {
	f := newFakePVE()
	for _, spec := range []MigrateSpec{{Mode: MigrateOut}, {Mode: "sideways"}} {
		if err := runMigrate(t, f, newMigrateEnv(), "", spec); err == nil {
			t.Errorf("spec %+v accepted", spec)
		}
	}
}
