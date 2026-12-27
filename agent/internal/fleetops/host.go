package fleetops

import (
	"context"
	"fmt"
	"os/exec"
	"strings"
	"time"
)

// rebootGrace is how long RebootHost waits to be stopped by the reboot it asked
// for. Generous: systemd stops every guest's unit before it reaches this one,
// and a hypervisor shutting down its guests in order can take minutes. A var so
// a test can shorten it.
var rebootGrace = 10 * time.Minute

// requestReboot is the actual request, a var so a test can replace it.
var requestReboot = func(ctx context.Context) error {
	cmd := exec.CommandContext(ctx, "systemctl", "reboot")
	if out, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("systemctl reboot: %w: %s", err, strings.TrimSpace(string(out)))
	}
	return nil
}

// RebootHost asks systemd to reboot, then WAITS TO BE STOPPED BY IT.
//
// `systemctl reboot` rather than the reboot(2) syscall so that services stop in
// order — on a hypervisor that means guests are shut down or suspended by their
// own units rather than losing power underneath them.
//
// It used to return as soon as systemctl did, which is the moment the reboot is
// QUEUED, not done. The task then finished as succeeded — in phase "rebooting",
// before the reboot — and after boot there was nothing left to resume, so the
// post-reboot verification never ran on any host. Observed on a maintenance run:
// every node reported success before going down, and whether the report beat
// the shutdown was a race.
//
// Now it returns only when this process's context is cancelled, which is what
// the reboot's SIGTERM does. The executor reads that as "interrupted", leaves
// the task RUNNING locally in phase "rebooting", and the agent that comes back
// resumes it into verifyAfterReboot — the design this was always meant to have.
//
// A reboot that never arrives is an error, not a success: the host said it was
// rebooting and did not, which is worth a failed task rather than a quiet one.
func RebootHost(ctx context.Context) error {
	if err := requestReboot(ctx); err != nil {
		return err
	}
	t := time.NewTimer(rebootGrace)
	defer t.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-t.C:
		return fmt.Errorf("asked systemd to reboot %s ago and this host is still running; "+
			"the reboot did not happen", rebootGrace)
	}
}
