package jobs

import (
	"strings"
	"testing"
	"time"

	"github.com/glueops/apiary/internal/models/tenant"
	"github.com/glueops/apiary/internal/repo"
)

const (
	currentDigest = "sha256:current"
	oldDigest     = "sha256:old"
)

// agentFirstFleet is a fleet whose control plane ships `currentDigest`.
func agentFirstFleet(t *testing.T) *mfleet {
	f := newFleet(t, "dc1")
	cfg := maintCfg
	cfg.AgentVersion = "dev-current"
	cfg.AgentDigests = map[string]bool{currentDigest: true}
	f.cfg = &cfg
	return f
}

func runningDigest(d string) nodeOpt {
	return func(_, bee map[string]any) { bee["agent_digest"] = d }
}

func (f *mfleet) taskKind(n tenant.MaintenanceRunNode) string {
	f.t.Helper()
	var task tenant.FleetTask
	if err := f.db.First(&task, "id = ?", *n.TaskID).Error; err != nil {
		f.t.Fatalf("load task: %v", err)
	}
	return task.Kind
}

// The agent comes back from its self-upgrade: online, on the build it was given.
func (f *mfleet) agentBack(hv tenant.Hypervisor, digest string) {
	f.heartbeat(hv)
	f.db.Model(&tenant.Bee{}).Where("id = ?", *hv.BeeID).Update("agent_digest", digest)
}

// An outdated agent is upgraded FIRST; the OS upgrade is queued only once the
// agent is back on the control plane's build, and the node then finishes as
// any other.
func TestMaintenanceUpgradesAnOutdatedAgentFirst(t *testing.T) {
	f := agentFirstFleet(t)
	hv := f.node("hv1", runningDigest(oldDigest))
	f.window(f.hive)
	f.tick()

	n := nodeByName(f.run(), "hv1")
	if n.Status != tenant.MaintenanceNodeUpgrading || n.Step != tenant.MaintenanceStepAgent {
		t.Fatalf("got %s/%s, want upgrading/agent", n.Status, n.Step)
	}
	if k := f.taskKind(n); k != repo.KindAgentUpgrade {
		t.Fatalf("first task %q, want the agent upgrade", k)
	}

	// The agent task is done but the agent is still restarting.
	f.finishTask(n, tenant.FleetTaskSucceeded, "")
	f.db.Model(&tenant.Bee{}).Where("id = ?", *hv.BeeID).
		Update("unavailable_until", f.now.Add(5*time.Minute))
	f.now = f.now.Add(time.Minute)
	f.tick()
	if again := nodeByName(f.run(), "hv1"); again.Step != tenant.MaintenanceStepAgent ||
		*again.TaskID != *n.TaskID {
		t.Fatal("moved to the OS upgrade while the agent was still restarting")
	}

	f.agentBack(hv, currentDigest)
	f.tick()
	up := nodeByName(f.run(), "hv1")
	if up.Step != tenant.MaintenanceStepUpgrade || f.taskKind(up) != repo.KindDistUpgrade {
		t.Fatalf("after the agent came back: step %s, task %s; want the dist-upgrade", up.Step, f.taskKind(up))
	}

	f.finishTask(up, tenant.FleetTaskSucceeded, "")
	f.now = f.now.Add(time.Minute)
	f.heartbeat(hv)
	f.tick()
	if done := nodeByName(f.run(), "hv1"); done.Status != tenant.MaintenanceNodeSucceeded {
		t.Fatalf("node %s %q, want succeeded", done.Status, done.Reason)
	}
	if r := f.run(); r.Status != tenant.MaintenanceRunSucceeded {
		t.Fatalf("run %s, want succeeded", r.Status)
	}
}

// A current agent goes straight to the OS upgrade.
func TestMaintenanceSkipsTheAgentStepForACurrentAgent(t *testing.T) {
	f := agentFirstFleet(t)
	f.node("hv1", runningDigest(currentDigest))
	f.window(f.hive)
	f.tick()
	n := nodeByName(f.run(), "hv1")
	if n.Step != tenant.MaintenanceStepUpgrade || f.taskKind(n) != repo.KindDistUpgrade {
		t.Fatalf("step %s task %s, want straight to the dist-upgrade", n.Step, f.taskKind(n))
	}
}

// An agent that cannot replace itself is not trusted with the OS upgrade.
func TestMaintenanceFailsTheNodeWhenItsAgentUpgradeFails(t *testing.T) {
	f := agentFirstFleet(t)
	f.node("hv1", runningDigest(oldDigest))
	f.window(f.hive)
	f.tick()
	f.finishTask(nodeByName(f.run(), "hv1"), tenant.FleetTaskFailed, "checksum mismatch")
	f.tick()
	n := nodeByName(f.run(), "hv1")
	if n.Status != tenant.MaintenanceNodeFailed ||
		!strings.Contains(n.Reason, "its agent could not be upgraded first: checksum mismatch") {
		t.Fatalf("got %s %q", n.Status, n.Reason)
	}
	var dist int64
	f.db.Model(&tenant.FleetTask{}).Where("kind = ?", repo.KindDistUpgrade).Count(&dist)
	if dist != 0 {
		t.Fatal("an OS upgrade was queued after the agent upgrade failed")
	}
}

// An agent that came back on its OLD binary (a rolled-back self-upgrade) must
// not be handed the OS upgrade; at the deadline the node fails and says why.
func TestMaintenanceWaitsForTheNewAgentBuildThenGivesUp(t *testing.T) {
	f := agentFirstFleet(t)
	hv := f.node("hv1", runningDigest(oldDigest))
	f.window(f.hive)
	f.tick()
	f.finishTask(nodeByName(f.run(), "hv1"), tenant.FleetTaskSucceeded, "")
	f.agentBack(hv, oldDigest)
	f.tick()
	if n := nodeByName(f.run(), "hv1"); n.Step != tenant.MaintenanceStepAgent {
		t.Fatal("an agent still on its old build was handed the OS upgrade")
	}
	f.now = f.now.Add(f.cfg.NodeDeadline + time.Minute)
	f.agentBack(hv, oldDigest)
	f.tick()
	n := nodeByName(f.run(), "hv1")
	if n.Status != tenant.MaintenanceNodeFailed || !strings.Contains(n.Reason, "did not come back on the new build") {
		t.Fatalf("got %s %q", n.Status, n.Reason)
	}
}
