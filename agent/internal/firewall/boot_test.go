package firewall

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// The host must come back from a reboot with its firewall, not without it.
//
// Before this, nothing restored the ruleset at boot: the agent re-applied it
// once it was running and had heard from the control plane, so every restart
// opened the ports the policy closes until then. Observed on a hypervisor whose
// `nft list ruleset` was empty immediately after boot and populated a while
// later.

func bootFile(p Plan) string { return pathsIn(p.Dir).boot }
func unitFile(p Plan) string { return filepath.Join(p.SystemdDir, BootUnitName) }

func TestAConfirmedRulesetIsSavedForBoot(t *testing.T) {
	r := &recorder{}
	p := aPlan(t)
	res, err := Apply(context.Background(), r, reachable, p)
	if err != nil || !res.Applied {
		t.Fatalf("apply: %+v %v", res, err)
	}
	if res.Warning != "" {
		t.Fatalf("a clean apply carried a warning: %s", res.Warning)
	}
	got, err := readFile(bootFile(p))
	if err != nil {
		t.Fatalf("nothing was saved for boot: %v", err)
	}
	if got != p.Content {
		t.Fatalf("boot would restore something other than what was confirmed:\n%s", got)
	}
	if !r.did("systemctl enable " + BootUnitName) {
		t.Fatalf("the boot unit was never enabled, so nothing loads the file: %v", r.cmds)
	}
	if r.did("enable --now") {
		t.Fatalf("the boot unit was started; the ruleset is already loaded: %v", r.cmds)
	}
}

// The saved copy is written AFTER the confirm, never before it. Saved earlier, a
// ruleset that cut the host off would be rolled back now and then reinstated by
// the next reboot, with no agent able to undo it.
func TestTheBootCopyIsWrittenOnlyAfterTheConfirm(t *testing.T) {
	r := &recorder{}
	p := aPlan(t)
	confirmedYet := false
	confirm := func(context.Context) error {
		if _, err := os.Stat(bootFile(p)); err == nil {
			t.Fatal("the boot copy existed before the confirm ran")
		}
		confirmedYet = true
		return nil
	}
	if _, err := Apply(context.Background(), r, confirm, p); err != nil {
		t.Fatalf("apply: %v", err)
	}
	if !confirmedYet {
		t.Fatal("confirm never ran")
	}
}

func TestARolledBackRulesetNeverReplacesTheBootCopy(t *testing.T) {
	r := &recorder{}
	p := aPlan(t)
	const previous = "flush ruleset\ntable inet filter { }\n# the last CONFIRMED revision\n"
	if err := os.WriteFile(bootFile(p), []byte(previous), 0o600); err != nil {
		t.Fatal(err)
	}
	res, err := Apply(context.Background(), r, unreachable, p)
	if err == nil || !res.RolledBack {
		t.Fatalf("expected a rollback: %+v %v", res, err)
	}
	got, _ := readFile(bootFile(p))
	if got != previous {
		t.Fatalf("a rolled-back ruleset became the one boot restores:\n%s", got)
	}
}

func TestARejectedRulesetIsNeverSavedForBoot(t *testing.T) {
	r := &recorder{failOn: "--check"}
	p := aPlan(t)
	if _, err := Apply(context.Background(), r, reachable, p); err == nil {
		t.Fatal("a rejected ruleset was reported as applied")
	}
	if _, err := os.Stat(bootFile(p)); err == nil {
		t.Fatal("a ruleset nft rejected was saved for boot")
	}
}

// The unit has to run before the network does, or the window it closes is
// merely shortened. And after nftables.service, so a hand-written
// /etc/nftables.conf left from before cannot be the ruleset left standing.
func TestTheBootUnitLoadsBeforeTheNetworkAndAfterNftablesConf(t *testing.T) {
	r := &recorder{}
	p := aPlan(t)
	if _, err := Apply(context.Background(), r, reachable, p); err != nil {
		t.Fatalf("apply: %v", err)
	}
	unit, err := readFile(unitFile(p))
	if err != nil {
		t.Fatalf("no boot unit written: %v", err)
	}
	for _, want := range []string{
		"DefaultDependencies=no",
		"Before=network-pre.target",
		"Wants=network-pre.target",
		"After=local-fs.target nftables.service",
		"ConditionPathExists=" + bootFile(p),
		"ExecStart=/usr/sbin/nft -f " + bootFile(p),
		"WantedBy=sysinit.target",
	} {
		if !strings.Contains(unit, want) {
			t.Errorf("boot unit is missing %q:\n%s", want, unit)
		}
	}
}

// An unchanged unit is not rewritten and systemd is not reloaded on every
// apply; a changed or missing one is.
func TestDaemonReloadOnlyWhenTheUnitChanges(t *testing.T) {
	p := aPlan(t)
	first := &recorder{}
	if _, err := Apply(context.Background(), first, reachable, p); err != nil {
		t.Fatal(err)
	}
	if !first.did("systemctl daemon-reload") {
		t.Fatalf("a newly written unit was not loaded: %v", first.cmds)
	}
	second := &recorder{}
	if _, err := Apply(context.Background(), second, reachable, p); err != nil {
		t.Fatal(err)
	}
	if second.did("systemctl daemon-reload") {
		t.Fatalf("reloaded systemd for a unit that had not changed: %v", second.cmds)
	}
}

// A unit somebody disabled by hand is enabled again on the next apply; checking
// only when the file changes would leave the gap open for good.
func TestADisabledBootUnitIsReEnabled(t *testing.T) {
	p := aPlan(t)
	if _, err := Apply(context.Background(), &recorder{}, reachable, p); err != nil {
		t.Fatal(err)
	}
	r := &recorder{} // is-enabled answers "" — i.e. not "enabled"
	if _, err := Apply(context.Background(), r, reachable, p); err != nil {
		t.Fatal(err)
	}
	if !r.did("systemctl enable " + BootUnitName) {
		t.Fatalf("a disabled boot unit stayed disabled: %v", r.cmds)
	}
}

// Failing to save is NOT failing to apply. The policy is enforced; reporting it
// as not applied would have the control plane chase a converged host.
func TestASaveFailureIsAWarningNotAFailedApply(t *testing.T) {
	r := &recorder{}
	p := aPlan(t)
	blocker := filepath.Join(t.TempDir(), "not-a-directory")
	if err := os.WriteFile(blocker, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	p.SystemdDir = blocker // a file where a directory should be: the unit cannot be written
	res, err := Apply(context.Background(), r, reachable, p)
	if err != nil {
		t.Fatalf("a boot-save failure failed the apply: %v", err)
	}
	if !res.Applied {
		t.Fatal("result says not applied")
	}
	if res.Warning == "" {
		t.Fatal("the save failure was swallowed without a warning")
	}
}
