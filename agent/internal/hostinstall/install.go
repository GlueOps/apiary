// Package hostinstall turns an unpacked binary into a running system service.
//
// It exists because the two onboarding paths did not produce the same host. The
// automated path uploads the binary, the unit and the environment file, reloads
// systemd and enables the service; the manual path — copy the binary, run
// `apiary-agent enrol` — obtained a credential and stopped. The host had an
// identity and no supervision: no unit, nothing started, no watchdog, and
// nothing to bring the agent back after a reboot. It heartbeated once, from the
// operator's shell, and then looked exactly like a host nobody had onboarded.
package hostinstall

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
)

// Paths systemd and the unit already agree on. Named here rather than inlined so
// the install and the unit cannot drift apart silently.
const (
	UnitPath  = "/etc/systemd/system/apiary-agent.service"
	ConfigDir = "/etc/apiary-agent"
	EnvPath   = ConfigDir + "/agent.env"
	// StateDir is named for the record even though nothing here creates it: it is
	// what the unit's StateDirectory= resolves to, and what the agent's default
	// AGENT_STATE_PATH sits inside.
	StateDir   = "/var/lib/apiary-agent"
	UnitName   = "apiary-agent.service"
	execMarker = "ExecStart="
)

// Plan is what to install.
type Plan struct {
	// Unit is the service file, before ExecStart is pointed at this binary.
	Unit []byte

	// BaseURL goes into the environment file as AGENT_BASE_URL.
	//
	// The unit passes no --config, so the agent reads AGENT_-prefixed environment
	// and nothing else. Without this it falls back to its compiled default of
	// localhost:8080 and talks to the hypervisor itself, which fails as a
	// connection refused that mentions neither enrolment nor configuration.
	BaseURL string

	// ExecPath is the binary the unit should run. Empty means "the binary running
	// this command", which is almost always right and is what makes the install
	// work wherever the operator put it.
	ExecPath string
}

// Runner executes the commands the install needs. An interface so the sequence
// is testable without systemd, and without root.
type Runner interface {
	Run(ctx context.Context, name string, args ...string) (string, error)
}

type execRunner struct{}

func (execRunner) Run(ctx context.Context, name string, args ...string) (string, error) {
	out, err := exec.CommandContext(ctx, name, args...).CombinedOutput()
	return string(out), err
}

// Install writes the unit and environment file and starts the service.
//
// Idempotent throughout. Re-running it is the documented way to repoint an agent
// at a different control plane or to repair a host whose unit was lost, and an
// install that only worked on a pristine machine would be useless for both.
func Install(ctx context.Context, p Plan) error {
	return installWith(ctx, execRunner{}, writeFile, p)
}

type writer func(path string, mode os.FileMode, content []byte) error

func writeFile(path string, mode os.FileMode, content []byte) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return fmt.Errorf("create %s: %w", filepath.Dir(path), err)
	}
	// Written beside the target and renamed, not written in place. A crash
	// halfway through leaves the previous unit intact rather than a truncated one
	// systemd will refuse to parse — and a truncated unit is a host that does not
	// come back after its next reboot.
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, content, mode); err != nil {
		return fmt.Errorf("write %s: %w", tmp, err)
	}
	if err := os.Rename(tmp, path); err != nil {
		_ = os.Remove(tmp)
		return fmt.Errorf("install %s: %w", path, err)
	}
	return nil
}

func installWith(ctx context.Context, r Runner, w writer, p Plan) error {
	if len(p.Unit) == 0 {
		return fmt.Errorf("install: no unit to write")
	}

	execPath := p.ExecPath
	if execPath == "" {
		exe, err := os.Executable()
		if err != nil {
			return fmt.Errorf("install: locate this binary: %w", err)
		}
		// Resolved, because a unit pointing at a symlink breaks the moment the
		// link is replaced — and /proc/self/exe style paths are meaningless to
		// systemd.
		if resolved, err := filepath.EvalSymlinks(exe); err == nil {
			exe = resolved
		}
		execPath = exe
	}

	unit, err := pointExecStartAt(p.Unit, execPath)
	if err != nil {
		return err
	}

	// The state directory is deliberately NOT created here. systemd creates it
	// from the unit's StateDirectory=, and store.Open creates it too — a third
	// creation would only differ from those two when it was wrong.
	if err := w(UnitPath, 0o644, unit); err != nil {
		return err
	}
	if p.BaseURL != "" {
		// MERGED, not overwritten. Onboarding writes this file first to hand the
		// agent its Proxmox credential, and install runs afterwards as part of
		// `enrol --install` — so writing the whole file here would delete the
		// credential moments after it arrived, and every cluster task would then
		// refuse on a host that had just been given everything it needed.
		//
		// 0600: it names the control plane and holds a Proxmox token, which is a
		// credential that can create and destroy guests.
		env, err := mergeEnv(EnvPath, map[string]string{"AGENT_BASE_URL": p.BaseURL})
		if err != nil {
			return err
		}
		if err := w(EnvPath, 0o600, env); err != nil {
			return err
		}
	}

	if out, err := r.Run(ctx, "systemctl", "daemon-reload"); err != nil {
		return fmt.Errorf("install: systemctl daemon-reload: %w (%s)", err, strings.TrimSpace(out))
	}
	// Enabled, so it survives a reboot. Enabling without starting leaves a host
	// that is onboarded and silent until someone power-cycles it; starting
	// without enabling leaves one that works until it reboots, which is worse
	// because it looks fine for weeks.
	if out, err := r.Run(ctx, "systemctl", "enable", UnitName); err != nil {
		return fmt.Errorf("install: systemctl enable %s: %w (%s)",
			UnitName, err, strings.TrimSpace(out))
	}
	// RESTARTED, not `enable --now`. The agent reads its identity, unit and
	// environment once at startup, and every reason to re-run install changes one
	// of them: `enrol --install` has just replaced the credential, and a re-run
	// to repoint the control plane has just rewritten AGENT_BASE_URL. `--now` on
	// an active unit is a no-op, so a running agent carried on presenting the
	// credential enrolment had just revoked and got 401 on every heartbeat until
	// someone restarted it by hand. On a stopped unit, restart simply starts it.
	if out, err := r.Run(ctx, "systemctl", "restart", UnitName); err != nil {
		return fmt.Errorf("install: systemctl restart %s: %w (%s)",
			UnitName, err, strings.TrimSpace(out))
	}
	return nil
}

// pointExecStartAt rewrites the unit's ExecStart to run this binary.
//
// The shipped unit says /usr/local/bin/apiary-agent because that is where the
// automated path puts it. A hand install puts the binary wherever the operator
// chose — /usr/sbin, /opt, a home directory during a trial — and a unit naming a
// path that does not exist fails at start with status=203/EXEC, which reads as a
// permissions problem rather than a wrong path.
//
// Rewritten rather than requiring the binary be moved: the install should work on
// the host as it is, not demand the host be rearranged first.
func pointExecStartAt(unit []byte, execPath string) ([]byte, error) {
	lines := bytes.Split(unit, []byte("\n"))
	found := false
	for i, line := range lines {
		if !bytes.HasPrefix(bytes.TrimSpace(line), []byte(execMarker)) {
			continue
		}
		// Everything after the binary is preserved — the shipped unit passes
		// `start`, and dropping the argument would leave systemd running the root
		// command, which prints help and exits 0. systemd would then report the
		// service as started and immediately dead, with nothing in the journal
		// that says why.
		rest := ""
		if fields := strings.Fields(string(line)); len(fields) > 1 {
			rest = " " + strings.Join(fields[1:], " ")
		}
		lines[i] = fmt.Appendf(nil, "%s%s%s", execMarker, execPath, rest)
		found = true
	}
	if !found {
		return nil, fmt.Errorf("install: the unit has no %s line, so there is nothing to run",
			execMarker)
	}
	return bytes.Join(lines, []byte("\n")), nil
}

// mergeEnv rewrites an environment file, replacing only the keys given.
//
// Keys are written in the order they were already in, with new ones appended,
// so a file an operator has read before still reads the same way. Comments and
// blank lines are preserved for the same reason: this is a file people edit, and
// silently reformatting it on every convergence is how an operator stops
// trusting that their edits survive.
func mergeEnv(path string, set map[string]string) ([]byte, error) {
	existing, err := os.ReadFile(path)
	if err != nil && !os.IsNotExist(err) {
		return nil, fmt.Errorf("read %s: %w", path, err)
	}

	written := make(map[string]bool, len(set))
	var out []string
	for _, line := range strings.Split(string(existing), "\n") {
		trimmed := strings.TrimSpace(line)
		if trimmed == "" || strings.HasPrefix(trimmed, "#") {
			out = append(out, line)
			continue
		}
		key, _, ok := strings.Cut(trimmed, "=")
		key = strings.TrimSpace(key)
		if ok {
			if v, replacing := set[key]; replacing {
				out = append(out, key+"="+v)
				written[key] = true
				continue
			}
		}
		out = append(out, line)
	}

	// Appended in a stable order, so two runs over the same inputs produce the
	// same file and a diff shows only what actually changed.
	remaining := make([]string, 0, len(set))
	for k := range set {
		if !written[k] {
			remaining = append(remaining, k)
		}
	}
	sort.Strings(remaining)
	for _, k := range remaining {
		out = append(out, k+"="+set[k])
	}

	body := strings.Join(out, "\n")
	body = strings.TrimRight(body, "\n") + "\n"
	return []byte(body), nil
}

// RefreshUnit rewrites the service file and reloads systemd, starting nothing.
//
// A fleet agent upgrade replaces the BINARY and nothing else: selfupgrade.Plan's
// Unit field is only the unit NAME to restart, and the upgrade task passes no
// unit content at all. So a change to the unit FILE could never reach a host
// that was already onboarded — it would apply to new hosts and quietly not to
// the fleet, which is the worst shape for a fix.
//
// That mattered concretely. Three hardening directives in this unit broke
// `apt-get dist-upgrade` on Proxmox — the agent's primary job — and correcting
// them was undeliverable to every host already running.
//
// Deliberately NOT `enable --now`, and no restart: the caller is the agent being
// replaced, and it restarts itself on its own schedule once the task's outcome
// has been reported. Restarting here would kill the process mid-report and the
// control plane would see the upgrade as never having finished.
func RefreshUnit(ctx context.Context, r Runner, unit []byte, execPath string) error {
	if len(unit) == 0 {
		return fmt.Errorf("refresh unit: nothing to write")
	}
	if execPath == "" {
		exe, err := os.Executable()
		if err != nil {
			return fmt.Errorf("refresh unit: locate this binary: %w", err)
		}
		// Resolved for the same reason install resolves it: a unit pointing at a
		// symlink breaks the moment the link is replaced.
		if resolved, rerr := filepath.EvalSymlinks(exe); rerr == nil {
			exe = resolved
		}
		execPath = exe
	}

	body, err := pointExecStartAt(unit, execPath)
	if err != nil {
		return err
	}
	if err := writeFile(UnitPath, 0o644, body); err != nil {
		return err
	}
	if out, err := r.Run(ctx, "systemctl", "daemon-reload"); err != nil {
		return fmt.Errorf("refresh unit: systemctl daemon-reload: %w (%s)", err, strings.TrimSpace(out))
	}
	return nil
}

// previousSuffix is what selfupgrade.Apply appends when it keeps the old binary.
const previousSuffix = ".previous"

// CanonicalExecPath strips the .previous suffixes an upgrade leaves behind.
//
// REPAIRS A SPECIFIC HISTORICAL FAULT. RefreshUnit used to resolve its own path
// with os.Executable(), which on Linux reads /proc/self/exe and follows the
// INODE — so once Apply had renamed the running binary to <path>.previous, that
// is what the unit was rewritten to point at. The next start ran the backup, the
// next upgrade renamed that, and the suffixes accumulated: hosts were found
// running apiary-agent.previous.previous.previous.previous.previous, five
// upgrades deep, each one reported as a success.
//
// Stripping them is what lets such a host converge on its own rather than
// needing to be visited. A path that never had the suffix is returned unchanged.
func CanonicalExecPath(p string) string {
	for strings.HasSuffix(p, previousSuffix) {
		p = strings.TrimSuffix(p, previousSuffix)
	}
	return p
}

// UnitExecPath reports the binary the installed unit is configured to run.
//
// The UNIT is the authority on what this host executes, not os.Executable():
// systemd starts what ExecStart names, and an upgrade that replaces some other
// file leaves the running one untouched however carefully it verifies itself.
// They agree on a healthy host and diverge on exactly the hosts that need
// fixing.
func UnitExecPath() (string, error) { return unitExecPathFrom(UnitPath) }

func unitExecPathFrom(path string) (string, error) {
	body, err := os.ReadFile(path)
	if err != nil {
		return "", fmt.Errorf("read %s: %w", path, err)
	}
	for _, line := range strings.Split(string(body), "\n") {
		t := strings.TrimSpace(line)
		if !strings.HasPrefix(t, execMarker) {
			continue
		}
		rest := strings.TrimSpace(strings.TrimPrefix(t, execMarker))
		// ExecStart may carry a leading '-' or '@' modifier and arguments after
		// the path. Only the first field is the binary.
		rest = strings.TrimLeft(rest, "-@+!")
		if fields := strings.Fields(rest); len(fields) > 0 {
			return fields[0], nil
		}
	}
	return "", fmt.Errorf("%s names no ExecStart", path)
}

// InstallTarget is the path an upgrade should replace on this host.
//
// The unit first, canonicalised; the running binary only when there is no unit
// to read — a hand-run agent during a trial, which has nothing to converge.
func InstallTarget() (string, error) {
	if p, err := UnitExecPath(); err == nil && strings.TrimSpace(p) != "" {
		return CanonicalExecPath(p), nil
	}
	exe, err := os.Executable()
	if err != nil {
		return "", fmt.Errorf("locate this binary: %w", err)
	}
	if resolved, rerr := filepath.EvalSymlinks(exe); rerr == nil {
		exe = resolved
	}
	return CanonicalExecPath(exe), nil
}
