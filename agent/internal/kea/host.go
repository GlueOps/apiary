package kea

import (
	"context"
	"crypto/md5" //nolint:gosec // compared with dpkg's own conffile checksum, which is md5
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"net"
	"os"
	"os/exec"
	"os/user"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

// Statuses, as the control plane knows them.
const (
	StatusOK                 = "ok"
	StatusStandbyUnsupported = "standby_unsupported"
	StatusInstallFailed      = "install_failed"
	StatusKeaTooOld          = "kea_too_old"
	StatusBridge             = "bridge_unusable"
	StatusInvalidConfig      = "invalid_config"
	StatusApplyFailed        = "apply_failed"
	StatusForeignConfig      = "foreign_config"
	StatusWaitingForPeer     = "waiting_for_peer"
	StatusPartnerUnreachable = "partner_unreachable"
	StatusHAAddress          = "ha_address_unusable"
)

const (
	pkg     = "kea-dhcp4-server"
	service = "kea-dhcp4-server"
	binary  = "kea-dhcp4"
)

// minVersion is the first Kea with the fixes for CVE-2025-32801, -32802 and
// -32803 (hook and file paths reachable through the command API).
var minVersion = [3]int{2, 6, 3}

// Runner executes commands; the same shape as the firewall's.
type Runner interface {
	Run(ctx context.Context, name string, args ...string) (string, error)
}

// Host is Kea on this machine. The zero values of the seams are the real
// thing; tests replace them.
type Host struct {
	Runner   Runner
	ConfPath string
	Socket   string

	lookPath func(string) (string, error)
	// bridge reports whether the interface exists and has an IPv4 address.
	bridge  func(name string) (exists, hasIPv4 bool, err error)
	chown   func(path string) error
	command func(ctx context.Context, socket, cmd string, args any) (*response, error)
	settle  time.Duration
	now     func() time.Time

	ids     *Identities
	hasAddr func(ip string) (bool, error)
	probe   func(ctx context.Context, ha HA) error
}

// NewHost is Kea as Debian installs it.
func NewHost(r Runner) *Host {
	h := &Host{
		Runner: r, ConfPath: "/etc/kea/kea-dhcp4.conf", Socket: SocketPath,
		lookPath: exec.LookPath, bridge: bridgeState, chown: chownToKea, command: command,
		settle: 10 * time.Second, now: time.Now,
		ids: NewIdentities(), hasAddr: addrOnHost,
	}
	h.probe = h.probePeer
	return h
}

// Identity is this host's HA certificate, made the first time it is asked
// for. Making one needs Kea installed: the files belong to its group.
func (h *Host) Identity(ctx context.Context) (Identity, error) {
	if r, ok := h.ensureKea(ctx); !ok {
		return Identity{}, errors.New(r.Detail)
	}
	return h.ids.Ensure()
}

// Result is what Apply did, for the control plane.
type Result struct {
	Status string
	Detail string
}

func fail(status, format string, args ...any) Result {
	d := fmt.Sprintf(format, args...)
	if len(d) > 500 {
		d = d[:500]
	}
	return Result{Status: status, Detail: d}
}

// Apply brings Kea to d. On any failure the config Kea was running stays
// running and on disk, and the result says why.
func (h *Host) Apply(ctx context.Context, d Desired, digest string) Result {
	if r, ok := h.ensureKea(ctx); !ok {
		return r
	}
	exists, hasIPv4, err := h.bridge(d.Bridge)
	switch {
	case err != nil:
		return fail(StatusBridge, "could not inspect %s: %v", d.Bridge, err)
	case !exists:
		return fail(StatusBridge, "the bridge %s does not exist on this host", d.Bridge)
	case !hasIPv4:
		// Kea starts, reports itself running, and opens no socket: it would
		// serve nothing while looking healthy.
		return fail(StatusBridge, "the bridge %s has no IPv4 address, so Kea cannot open a socket on it; "+
			"any address will do, it need not be in a served block", d.Bridge)
	}
	if owned, err := h.owned(ctx, true); err != nil {
		return fail(StatusApplyFailed, "could not read %s: %v", h.ConfPath, err)
	} else if !owned {
		return fail(StatusForeignConfig, "%s was not written by apiary; it is left as it is", h.ConfPath)
	}

	peerFile := ""
	if d.HA != nil {
		ha := *d.HA // a copy: the file paths are this host's, not the caller's
		if r, ok := h.prepareHA(&ha); !ok {
			return r
		}
		d.HA, peerFile = &ha, ha.TrustAnchor
	}

	conf, err := Render(d, digest)
	if err != nil {
		return fail(StatusInvalidConfig, "%v", err)
	}
	tmp, err := h.writeTemp(conf)
	if err != nil {
		return fail(StatusApplyFailed, "%v", err)
	}
	defer os.Remove(tmp) // gone after the rename; cleans up on every failure
	if out, err := h.Runner.Run(ctx, binary, "-t", tmp); err != nil {
		return fail(StatusInvalidConfig, "kea-dhcp4 -t refused the config: %s", lastError(out, err))
	}

	prev := h.ConfPath + ".apiary-prev"
	hadPrev := false
	if old, err := os.ReadFile(h.ConfPath); err == nil {
		if err := writeAs(prev, old, h.chown); err != nil {
			return fail(StatusApplyFailed, "could not keep the running config: %v", err)
		}
		hadPrev = true
	} else if !errors.Is(err, fs.ErrNotExist) {
		return fail(StatusApplyFailed, "could not read %s: %v", h.ConfPath, err)
	}
	if err := os.Rename(tmp, h.ConfPath); err != nil {
		return fail(StatusApplyFailed, "could not put the config in place: %v", err)
	}

	restore := func() {
		if hadPrev {
			_ = os.Rename(prev, h.ConfPath)
		} else {
			_ = os.Remove(h.ConfPath)
		}
	}
	if h.running(ctx) {
		if r, err := h.command(ctx, h.Socket, "config-reload", nil); err != nil || r.Result != resultSuccess {
			restore()
			// Kea keeps its running config when a reload fails, so this only
			// puts the file back in step with what is serving.
			_, _ = h.command(ctx, h.Socket, "config-reload", nil)
			return fail(StatusApplyFailed, "Kea refused the reload: %s", respText(r, err))
		}
	} else {
		for _, args := range [][]string{{"enable", service}, {"restart", service}} {
			if out, err := h.Runner.Run(ctx, "systemctl", args...); err != nil {
				restore()
				return fail(StatusApplyFailed, "systemctl %s: %s", args[0], lastError(out, err))
			}
		}
	}
	if got := h.servingDigest(ctx); got != digest {
		return fail(StatusApplyFailed, "Kea is not serving the new config (serving %q)", got)
	}
	// Only now: until the new config is the one serving, the old one may
	// still need the partner certificate it was validated with.
	h.ids.PrunePeerCerts(peerFile)
	return Result{Status: StatusOK}
}

// prepareHA checks the HA address is this host's and puts the TLS files in
// place, filling in their paths.
func (h *Host) prepareHA(ha *HA) (Result, bool) {
	present, err := h.hasAddr(ha.ThisAddress)
	switch {
	case err != nil:
		return fail(StatusHAAddress, "could not list this host's addresses: %v", err), false
	case !present:
		return fail(StatusHAAddress, "the HA address %s is not assigned on this host; Kea's HA "+
			"listener binds to it", ha.ThisAddress), false
	}
	id, err := h.ids.Ensure()
	if err != nil {
		return fail(StatusApplyFailed, "%v", err), false
	}
	peer, err := h.ids.PeerCertFile(ha.PeerCert)
	if err != nil {
		return fail(StatusInvalidConfig, "%v", err), false
	}
	ha.CertFile, ha.KeyFile, ha.TrustAnchor = id.CertFile, id.KeyFile, peer
	return Result{}, true
}

// Stop stops and disables a Kea that apiary configured, for a host that no
// longer serves DHCP or is only a standby. A Kea apiary did not configure is
// not touched.
func (h *Host) Stop(ctx context.Context) error {
	if _, err := h.lookPath(binary); err != nil {
		return nil // never installed
	}
	ours, err := h.owned(ctx, false)
	if err != nil || !ours {
		return err
	}
	if out, err := h.Runner.Run(ctx, "systemctl", "disable", "--now", service); err != nil {
		return fmt.Errorf("systemctl disable --now %s: %s", service, lastError(out, err))
	}
	return nil
}

// Leases reads the current leases from Kea.
func (h *Host) Leases(ctx context.Context) ([]Lease, error) {
	r, err := h.command(ctx, h.Socket, "lease4-get-all", nil)
	if err != nil {
		return nil, err
	}
	return parseLeases(r, h.now())
}

// ensureKea installs Kea when it is missing and refuses one too old to run.
// Only from the host's existing apt sources: no repository or key is added.
func (h *Host) ensureKea(ctx context.Context) (Result, bool) {
	if _, err := h.lookPath(binary); err != nil {
		install := []string{"DEBIAN_FRONTEND=noninteractive", "apt-get", "install", "-y", "-q",
			"--no-install-recommends", pkg}
		out, err := h.Runner.Run(ctx, "env", install...)
		if err != nil {
			// A host whose package index has never been fetched cannot find
			// the package at all; one update, then one more try.
			if _, uerr := h.Runner.Run(ctx, "apt-get", "update", "-q"); uerr == nil {
				out, err = h.Runner.Run(ctx, "env", install...)
			}
		}
		if err != nil {
			return fail(StatusInstallFailed, "apt-get install %s: %s", pkg, lastError(out, err)), false
		}
	}
	out, err := h.Runner.Run(ctx, binary, "-V")
	if err != nil {
		return fail(StatusInstallFailed, "kea-dhcp4 -V: %s", lastError(out, err)), false
	}
	v, ok := parseVersion(out)
	if !ok {
		return fail(StatusKeaTooOld, "could not read the Kea version from %q", firstLine(out)), false
	}
	if less(v, minVersion) {
		return fail(StatusKeaTooOld, "Kea %d.%d.%d is older than 2.6.3, which fixed CVE-2025-32801/32802/32803",
			v[0], v[1], v[2]), false
	}
	return Result{}, true
}

// owned reports whether apiary may write ConfPath: it is absent, carries the
// apiary marker, or — when allowDefault — is the package's untouched default,
// which serves no interface.
func (h *Host) owned(ctx context.Context, allowDefault bool) (bool, error) {
	raw, err := os.ReadFile(h.ConfPath)
	if errors.Is(err, fs.ErrNotExist) {
		return allowDefault, nil
	}
	if err != nil {
		return false, err
	}
	if MarkerOf(raw) != nil {
		return true, nil
	}
	if !allowDefault {
		return false, nil
	}
	sum := md5.Sum(raw) //nolint:gosec // see the import
	return h.conffileSum(ctx) == hex.EncodeToString(sum[:]), nil
}

// conffileSum is dpkg's checksum of the config file as the package shipped it.
func (h *Host) conffileSum(ctx context.Context) string {
	out, err := h.Runner.Run(ctx, "dpkg-query", "-W", "-f=${Conffiles}\n", pkg)
	if err != nil {
		return ""
	}
	for _, line := range strings.Split(out, "\n") {
		f := strings.Fields(line)
		if len(f) >= 2 && f[0] == h.ConfPath {
			return f[1]
		}
	}
	return ""
}

// MarkerOf returns the apiary marker in a Kea config, or nil.
func MarkerOf(conf []byte) *Marker {
	var c struct {
		Dhcp4 struct {
			UserContext struct {
				Apiary *Marker `json:"apiary"`
			} `json:"user-context"`
		} `json:"Dhcp4"`
	}
	if json.Unmarshal(conf, &c) != nil {
		return nil
	}
	return c.Dhcp4.UserContext.Apiary
}

func (h *Host) running(ctx context.Context) bool {
	r, err := h.command(ctx, h.Socket, "status-get", nil)
	return err == nil && r.Result == resultSuccess
}

// servingDigest asks Kea which apiary config it is running, waiting a little
// for a restarted Kea to open its socket.
func (h *Host) servingDigest(ctx context.Context) string {
	deadline := time.Now().Add(h.settle)
	for {
		if r, err := h.command(ctx, h.Socket, "config-get", nil); err == nil && r.Result == resultSuccess {
			if m := MarkerOf(r.Arguments); m != nil {
				return m.Digest
			}
			return ""
		}
		if time.Now().After(deadline) || ctx.Err() != nil {
			return ""
		}
		time.Sleep(250 * time.Millisecond)
	}
}

// writeTemp writes conf next to ConfPath, so the rename into place is atomic
// and the file sits where Kea's AppArmor profile lets it read.
func (h *Host) writeTemp(conf []byte) (string, error) {
	f, err := os.CreateTemp(filepath.Dir(h.ConfPath), ".kea-dhcp4.conf.apiary-*")
	if err != nil {
		return "", fmt.Errorf("could not write the new config: %w", err)
	}
	name := f.Name()
	_, werr := f.Write(conf)
	cerr := f.Close()
	// 0640 root:_kea: Kea runs as _kea and reads its config through the group.
	if err := errors.Join(werr, cerr, os.Chmod(name, 0o640), h.chown(name)); err != nil { //nolint:gosec // see above
		_ = os.Remove(name)
		return "", fmt.Errorf("could not write the new config: %w", err)
	}
	return name, nil
}

func writeAs(path string, data []byte, chown func(string) error) error {
	if err := os.WriteFile(path, data, 0o640); err != nil {
		return err
	}
	return chown(path)
}

// chownToKea gives a file to root:_kea, so the Kea daemon (User=_kea) can read
// it and nothing else can write it.
func chownToKea(path string) error {
	g, err := user.LookupGroup("_kea")
	if err != nil {
		return err
	}
	gid, err := strconv.Atoi(g.Gid)
	if err != nil {
		return err
	}
	return os.Chown(path, 0, gid)
}

func bridgeState(name string) (bool, bool, error) {
	ifc, err := net.InterfaceByName(name)
	if err != nil {
		var nerr *net.OpError
		if errors.As(err, &nerr) || strings.Contains(err.Error(), "no such network interface") {
			return false, false, nil
		}
		return false, false, err
	}
	addrs, err := ifc.Addrs()
	if err != nil {
		return true, false, err
	}
	for _, a := range addrs {
		if n, ok := a.(*net.IPNet); ok && n.IP.To4() != nil {
			return true, true, nil
		}
	}
	return true, false, nil
}

func parseVersion(out string) ([3]int, bool) {
	var v [3]int
	f := strings.Fields(firstLine(out))
	if len(f) == 0 {
		return v, false
	}
	parts := strings.SplitN(f[0], ".", 3)
	if len(parts) != 3 {
		return v, false
	}
	for i, p := range parts {
		// "2.6.3-1+deb13u1" style suffixes on the last part.
		digits := strings.FieldsFunc(p, func(r rune) bool { return r < '0' || r > '9' })
		if len(digits) == 0 || !strings.HasPrefix(p, digits[0]) {
			return v, false
		}
		n, err := strconv.Atoi(digits[0])
		if err != nil {
			return v, false
		}
		v[i] = n
	}
	return v, true
}

func less(a, b [3]int) bool {
	for i := range a {
		if a[i] != b[i] {
			return a[i] < b[i]
		}
	}
	return false
}

func firstLine(s string) string {
	s, _, _ = strings.Cut(strings.TrimSpace(s), "\n")
	return s
}

// lastError is the most useful line of a failed command's output: Kea's last
// ERROR line when there is one, otherwise the last line.
func lastError(out string, err error) string {
	lines := strings.Split(strings.TrimSpace(out), "\n")
	for i := len(lines) - 1; i >= 0; i-- {
		if strings.Contains(lines[i], "ERROR") {
			return strings.TrimSpace(lines[i])
		}
	}
	if l := strings.TrimSpace(lines[len(lines)-1]); l != "" {
		return l
	}
	return err.Error()
}

func respText(r *response, err error) string {
	if err != nil {
		return err.Error()
	}
	if r == nil {
		return "no response"
	}
	return r.Text
}
