package kea

import (
	"bytes"
	"context"
	"crypto/md5" //nolint:gosec // matches dpkg
	"encoding/hex"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// fakeRunner answers commands from a script and records what ran.
type fakeRunner struct {
	ran     []string
	answers map[string]func() (string, error)
}

func (f *fakeRunner) Run(_ context.Context, name string, args ...string) (string, error) {
	cmd := strings.Join(append([]string{name}, args...), " ")
	f.ran = append(f.ran, cmd)
	for prefix, ans := range f.answers {
		if strings.HasPrefix(cmd, prefix) {
			return ans()
		}
	}
	return "", nil
}

func (f *fakeRunner) did(prefix string) bool {
	for _, c := range f.ran {
		if strings.HasPrefix(c, prefix) {
			return true
		}
	}
	return false
}

// fakeKea is Kea's control socket: it serves whatever config was last
// reloaded from disk.
type fakeKea struct {
	running    bool
	conf       string
	serving    []byte
	failReload bool
	leases     string
	status     string // status-get's arguments, raw JSON
}

func (k *fakeKea) command(_ context.Context, _ string, cmd string, _ any) (*response, error) {
	if !k.running {
		return nil, errors.New("connect: no such file or directory")
	}
	switch cmd {
	case "status-get":
		if k.status != "" {
			return &response{Result: 0, Arguments: json.RawMessage(k.status)}, nil
		}
		return &response{Result: 0}, nil
	case "config-reload":
		if k.failReload {
			return &response{Result: 1, Text: "Config reload failed: boom"}, nil
		}
		k.serving, _ = os.ReadFile(k.conf)
		return &response{Result: 0}, nil
	case "config-get":
		return &response{Result: 0, Arguments: k.serving}, nil
	case "lease4-get-all":
		var r response
		_ = json.Unmarshal([]byte(k.leases), &r)
		return &r, nil
	}
	return &response{Result: 2, Text: "unknown command"}, nil
}

const packageDefault = "// the package's example config\n{ \"Dhcp4\": { \"interfaces-config\": { \"interfaces\": [ ] } } }\n"

func newTestHost(t *testing.T) (*Host, *fakeRunner, *fakeKea) {
	t.Helper()
	dir := t.TempDir()
	conf := filepath.Join(dir, "kea-dhcp4.conf")
	sum := md5.Sum([]byte(packageDefault)) //nolint:gosec
	r := &fakeRunner{answers: map[string]func() (string, error){
		"kea-dhcp4 -V": func() (string, error) { return "2.6.3 (tarball)\npremium: no\n", nil },
		"dpkg-query": func() (string, error) {
			return " /etc/apparmor.d/usr.sbin.kea-dhcp4 5a12\n " + conf + " " + hex.EncodeToString(sum[:]) + "\n", nil
		},
	}}
	k := &fakeKea{conf: conf}
	h := &Host{
		Runner: r, ConfPath: conf, Socket: "/nonexistent",
		lookPath: func(string) (string, error) { return "/usr/sbin/kea-dhcp4", nil },
		bridge:   func(string) (bool, bool, error) { return true, true, nil },
		chown:    func(string) error { return nil },
		command:  k.command,
		now:      func() time.Time { return time.Unix(1797117100, 0) },
		hasAddr:  func(string) (bool, error) { return true, nil },
	}
	h.ids = &Identities{Dir: filepath.Join(dir, "apiary-ha"), chown: h.chown, now: h.now}
	h.probe = func(context.Context, HA) error { return nil }
	// systemctl restart starts Kea on whatever is on disk.
	r.answers["systemctl restart"] = func() (string, error) {
		k.running = true
		k.serving, _ = os.ReadFile(conf)
		return "", nil
	}
	return h, r, k
}

func TestApplyInstallsValidatesStartsAndVerifies(t *testing.T) {
	h, r, _ := newTestHost(t)
	installed := false
	h.lookPath = func(string) (string, error) {
		if installed {
			return "/usr/sbin/kea-dhcp4", nil
		}
		return "", errors.New("not found")
	}
	r.answers["env DEBIAN_FRONTEND=noninteractive apt-get install"] = func() (string, error) {
		installed = true
		return "", nil
	}
	if res := h.Apply(context.Background(), desired(), "sha256:one"); res.Status != StatusOK {
		t.Fatalf("result = %+v", res)
	}
	for _, want := range []string{"env DEBIAN_FRONTEND=noninteractive apt-get install -y -q --no-install-recommends kea-dhcp4-server",
		"kea-dhcp4 -t ", "systemctl enable kea-dhcp4-server", "systemctl restart kea-dhcp4-server"} {
		if !r.did(want) {
			t.Fatalf("did not run %q; ran %q", want, r.ran)
		}
	}
	// A11: nothing but the package, from the sources the host already has.
	for _, c := range r.ran {
		if strings.Contains(c, "add-apt-repository") || strings.Contains(c, "sources.list") || strings.Contains(c, "gpg") {
			t.Fatalf("ran %q", c)
		}
	}
	raw, _ := os.ReadFile(h.ConfPath)
	if m := MarkerOf(raw); m == nil || m.Digest != "sha256:one" {
		t.Fatal("the config on disk is not the new one")
	}
	left, _ := filepath.Glob(filepath.Join(filepath.Dir(h.ConfPath), ".kea-dhcp4.conf.apiary-*"))
	if len(left) != 0 {
		t.Fatalf("temporary files left behind: %v", left)
	}
}

func TestApplyReloadsARunningKea(t *testing.T) {
	h, r, k := newTestHost(t)
	k.running = true
	if res := h.Apply(context.Background(), desired(), "sha256:two"); res.Status != StatusOK {
		t.Fatalf("result = %+v", res)
	}
	if r.did("systemctl") {
		t.Fatalf("a running Kea was restarted rather than reloaded: %q", r.ran)
	}
	if m := MarkerOf(k.serving); m == nil || m.Digest != "sha256:two" {
		t.Fatal("Kea was not reloaded onto the new config")
	}
}

// A7: a config kea-dhcp4 -t refuses never reaches the running path.
func TestApplyKeepsTheOldConfigWhenValidationFails(t *testing.T) {
	h, r, k := newTestHost(t)
	k.running = true
	old, _ := Render(desired(), "sha256:old")
	_ = os.WriteFile(h.ConfPath, old, 0o640)
	r.answers["kea-dhcp4 -t"] = func() (string, error) {
		return "INFO something\nERROR [kea-dhcp4.dhcp4] DHCP4_PARSER_FAIL bad thing\n", errors.New("exit status 1")
	}
	res := h.Apply(context.Background(), desired(), "sha256:new")
	if res.Status != StatusInvalidConfig || !strings.Contains(res.Detail, "DHCP4_PARSER_FAIL") {
		t.Fatalf("result = %+v", res)
	}
	if got, _ := os.ReadFile(h.ConfPath); !bytes.Equal(got, old) {
		t.Fatal("the old config was replaced")
	}
	left, _ := filepath.Glob(filepath.Join(filepath.Dir(h.ConfPath), ".kea-dhcp4.conf.apiary-*"))
	if len(left) != 0 {
		t.Fatalf("temporary files left behind: %v", left)
	}
}

// A7: a reload Kea refuses puts the previous file back.
func TestApplyRestoresTheOldConfigWhenTheReloadFails(t *testing.T) {
	h, _, k := newTestHost(t)
	k.running = true
	old, _ := Render(desired(), "sha256:old")
	_ = os.WriteFile(h.ConfPath, old, 0o640)
	k.failReload = true
	res := h.Apply(context.Background(), desired(), "sha256:new")
	if res.Status != StatusApplyFailed || !strings.Contains(res.Detail, "boom") {
		t.Fatalf("result = %+v", res)
	}
	if got, _ := os.ReadFile(h.ConfPath); !bytes.Equal(got, old) {
		t.Fatal("the old config was not restored")
	}
}

func TestApplyReportsWhenKeaDoesNotServeTheNewConfig(t *testing.T) {
	h, r, _ := newTestHost(t)
	r.answers["systemctl restart"] = func() (string, error) { return "", nil } // Kea never comes up
	h.settle = 0
	if res := h.Apply(context.Background(), desired(), "d"); res.Status != StatusApplyFailed {
		t.Fatalf("result = %+v", res)
	}
}

// A14: a config apiary did not write is neither replaced nor stopped. The
// package's untouched default, which serves nothing, may be replaced.
func TestApplyAndStopLeaveAForeignConfigAlone(t *testing.T) {
	h, r, k := newTestHost(t)
	k.running = true
	foreign := []byte(`{"Dhcp4": {"interfaces-config": {"interfaces": ["eth0"]}}}`)
	_ = os.WriteFile(h.ConfPath, foreign, 0o640)
	if res := h.Apply(context.Background(), desired(), "d"); res.Status != StatusForeignConfig {
		t.Fatalf("result = %+v", res)
	}
	if err := h.Stop(context.Background()); err != nil || r.did("systemctl") {
		t.Fatalf("stop on a foreign config: err %v, ran %q", err, r.ran)
	}
	if got, _ := os.ReadFile(h.ConfPath); !bytes.Equal(got, foreign) {
		t.Fatal("the foreign config was touched")
	}

	_ = os.WriteFile(h.ConfPath, []byte(packageDefault), 0o640)
	if res := h.Apply(context.Background(), desired(), "d"); res.Status != StatusOK {
		t.Fatalf("over the package default: %+v", res)
	}
}

func TestStopStopsOnlyApiarysKea(t *testing.T) {
	h, r, _ := newTestHost(t)
	_ = os.WriteFile(h.ConfPath, []byte(packageDefault), 0o640)
	if err := h.Stop(context.Background()); err != nil || r.did("systemctl") {
		t.Fatalf("stopped the package default: %v %q", err, r.ran)
	}
	ours, _ := Render(desired(), "d")
	_ = os.WriteFile(h.ConfPath, ours, 0o640)
	if err := h.Stop(context.Background()); err != nil || !r.did("systemctl disable --now kea-dhcp4-server") {
		t.Fatalf("did not stop apiary's Kea: %v %q", err, r.ran)
	}
}

// A10: a Kea without the CVE-2025-3280x fixes is refused.
func TestApplyRefusesAnOldKea(t *testing.T) {
	h, r, _ := newTestHost(t)
	r.answers["kea-dhcp4 -V"] = func() (string, error) { return "2.6.2 (tarball)\n", nil }
	if res := h.Apply(context.Background(), desired(), "d"); res.Status != StatusKeaTooOld {
		t.Fatalf("result = %+v", res)
	}
	if r.did("kea-dhcp4 -t") {
		t.Fatal("went on to validate a config for a Kea it refused")
	}
}

func TestApplyRefusesABridgeKeaCannotUse(t *testing.T) {
	h, _, _ := newTestHost(t)
	h.bridge = func(string) (bool, bool, error) { return true, false, nil }
	res := h.Apply(context.Background(), desired(), "d")
	if res.Status != StatusBridge || !strings.Contains(res.Detail, "no IPv4 address") {
		t.Fatalf("result = %+v", res)
	}
	h.bridge = func(string) (bool, bool, error) { return false, false, nil }
	if res := h.Apply(context.Background(), desired(), "d"); res.Status != StatusBridge {
		t.Fatalf("result = %+v", res)
	}
}

func TestInstallRetriesOnceAfterAnUpdate(t *testing.T) {
	h, r, _ := newTestHost(t)
	h.lookPath = func(string) (string, error) { return "", errors.New("not found") }
	r.answers["env DEBIAN_FRONTEND"] = func() (string, error) {
		return "E: Unable to locate package kea-dhcp4-server", errors.New("exit status 100")
	}
	res := h.Apply(context.Background(), desired(), "d")
	if res.Status != StatusInstallFailed || !strings.Contains(res.Detail, "Unable to locate") || !r.did("apt-get update") {
		t.Fatalf("result = %+v, ran %q", res, r.ran)
	}
}

// From Debian trixie's Kea 2.6.3, plus an expired, a reclaimed and a declined
// lease.
const leaseResponse = `{ "arguments": { "leases": [
 { "client-id": "01:bc:24:11:aa:bb:cc", "cltt": 1797117100, "fqdn-fwd": false, "fqdn-rev": false, "hostname": "web01.", "hw-address": "bc:24:11:aa:bb:cc", "ip-address": "198.51.100.100", "state": 0, "subnet-id": 1, "valid-lft": 3600 },
 { "client-id": "ff:5a:3b:2c:1d:00:01:00:01:2c:3d:4e:5f:bc:24:11:aa:bb:cd", "cltt": 1797117000, "hostname": "db\u001b[31m", "hw-address": "bc:24:11:aa:bb:cd", "ip-address": "198.51.100.101", "state": 0, "subnet-id": 1, "valid-lft": 3600 },
 { "hw-address": "bc:24:11:aa:bb:ce", "ip-address": "198.51.100.102", "state": 0, "cltt": 1797100000, "valid-lft": 600 },
 { "hw-address": "bc:24:11:aa:bb:cf", "ip-address": "198.51.100.103", "state": 2, "cltt": 1797117000, "valid-lft": 3600 },
 { "hw-address": "00:00:00:00:00:00", "ip-address": "198.51.100.104", "state": 1, "cltt": 1797117000, "valid-lft": 3600 }
] }, "result": 0, "text": "5 IPv4 lease(s) found." }`

func TestLeasesKeepWhatHoldsAnAddressNow(t *testing.T) {
	h, _, k := newTestHost(t)
	k.running, k.leases = true, leaseResponse
	ls, err := h.Leases(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(ls) != 3 {
		t.Fatalf("leases = %+v, want the two assigned and the declined", ls)
	}
	if ls[0].Hostname != "web01" || ls[0].ClientID != "01:bc:24:11:aa:bb:cc" ||
		!ls[0].ExpiresAt.Equal(time.Unix(1797117100+3600, 0)) {
		t.Fatalf("first lease = %+v", ls[0])
	}
	if strings.ContainsRune(ls[1].Hostname, 0x1b) {
		t.Fatalf("hostname kept an escape: %q", ls[1].Hostname)
	}
	if ls[2].State != "declined" {
		t.Fatalf("third lease = %+v", ls[2])
	}

	k.leases = `{ "arguments": { "leases": [] }, "result": 3, "text": "0 IPv4 lease(s) found." }`
	if ls, err := h.Leases(context.Background()); err != nil || len(ls) != 0 {
		t.Fatalf("empty: %v %v", ls, err)
	}
}

func TestLeasesDigestIgnoresRenewals(t *testing.T) {
	a := []Lease{{IP: "1", MAC: "m", ExpiresAt: time.Unix(1, 0)}}
	b := []Lease{{IP: "1", MAC: "m", ExpiresAt: time.Unix(2, 0)}}
	c := []Lease{{IP: "1", MAC: "n"}}
	if LeasesDigest(a) != LeasesDigest(b) || LeasesDigest(a) == LeasesDigest(c) {
		t.Fatal("lease digest")
	}
}

func TestParseVersion(t *testing.T) {
	for in, want := range map[string][3]int{
		"2.6.3 (tarball)\npremium: no": {2, 6, 3},
		"3.0.4":                        {3, 0, 4},
		"2.6.3-1+deb13u1":              {2, 6, 3},
	} {
		if got, ok := parseVersion(in); !ok || got != want {
			t.Fatalf("%q: %v %v", in, got, ok)
		}
	}
	for _, in := range []string{"", "kea", "2.6", "x.6.3"} {
		if _, ok := parseVersion(in); ok {
			t.Fatalf("%q parsed", in)
		}
	}
}
