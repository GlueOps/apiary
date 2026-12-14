package kea

import (
	"bytes"
	"encoding/json"
	"flag"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

var update = flag.Bool("update", false, "rewrite the golden files")

func desired() Desired {
	return Desired{
		NetworkID: "11111111-1111-1111-1111-111111111111", Bridge: "vmbr_public", MACPrefix: "bc:24:11",
		ServerIdentifier: "192.0.2.9", NextServer: "192.0.2.5", BootFile: "debian-installer/amd64/bootnetx64.efi",
		Subnets: []Subnet{
			{
				ID: 1, CIDR: "192.0.2.0/27", Gateway: "192.0.2.1", DNSServers: nil,
				LeaseSeconds: 600, RenewSeconds: 150, RebindSeconds: 300,
			},
			{
				ID: 2, CIDR: "198.51.100.0/24", Gateway: "198.51.100.1", DNSServers: []string{"9.9.9.9", "1.1.1.1"},
				LeaseSeconds: 3600, RenewSeconds: 900, RebindSeconds: 1800,
				Pools:        []Pool{{"198.51.100.100", "198.51.100.120"}},
				Reservations: []Reservation{{IP: "198.51.100.10", MAC: "BC:24:11:00:00:01"}},
			},
		},
	}
}

// The golden file was checked with kea-dhcp4 -t from Debian trixie's Kea
// 2.6.3 (with the bridge renamed to one that existed), and served a lease to
// a bc:24:11 client while refusing an 02: one.
func TestRenderGolden(t *testing.T) {
	got, err := Render(desired(), "sha256:abc")
	if err != nil {
		t.Fatal(err)
	}
	golden := filepath.Join("testdata", "kea-dhcp4.golden.json")
	if *update {
		if err := os.WriteFile(golden, got, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	want, err := os.ReadFile(golden)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, want) {
		t.Fatalf("render drifted from the golden file; if intended, re-check it with kea-dhcp4 -t and run with -update\n%s", got)
	}
	if m := MarkerOf(got); m == nil || m.Digest != "sha256:abc" || m.NetworkID != desired().NetworkID {
		t.Fatalf("marker = %+v", m)
	}
}

// A5: with the MAC filter on, every pool and the boot class are restricted to
// our guests; with it off, the guest class does not exist at all.
func TestRenderRestrictsPoolsAndBootToGuests(t *testing.T) {
	var c config
	raw, _ := Render(desired(), "d")
	if err := json.Unmarshal(raw, &c); err != nil {
		t.Fatal(err)
	}
	for _, s := range c.Dhcp4.SharedNetworks[0].Subnet4 {
		for _, p := range s.Pools {
			if p.ClientClass != guestClass {
				t.Fatalf("pool %s is open to anyone", p.Pool)
			}
		}
	}
	boot := c.Dhcp4.ClientClasses[1]
	if boot.Name != bootClass || !strings.HasPrefix(boot.Test, "member('"+guestClass+"') and ") {
		t.Fatalf("boot class = %+v", boot)
	}
	if c.Dhcp4.ClientClasses[0].Test != "substring(pkt4.mac,0,3) == 0xbc2411" {
		t.Fatalf("guest test = %q", c.Dhcp4.ClientClasses[0].Test)
	}

	d := desired()
	d.MACPrefix, d.BootFile = "", ""
	raw, _ = Render(d, "d")
	if strings.Contains(string(raw), guestClass) || strings.Contains(string(raw), bootClass) {
		t.Fatalf("an unfiltered render mentions the guest or boot class:\n%s", raw)
	}
}

// A8: what an operator typed never shapes the document or an expression.
func TestRenderRefusesWhatItCannotPlaceSafely(t *testing.T) {
	cases := map[string]func(*Desired){
		"bridge with a quote":       func(d *Desired) { d.Bridge = `br0"` },
		"bridge too long":           func(d *Desired) { d.Bridge = "vmbr0123456789abc" },
		"prefix into an expression": func(d *Desired) { d.MACPrefix = "bc:24:11') or ('x" },
		"prefix with capitals":      func(d *Desired) { d.MACPrefix = "BC:24:11" },
		"boot file with braces":     func(d *Desired) { d.BootFile = `x"}],"hooks-libraries":[{"library":"/tmp/evil.so"` },
		"boot without next server":  func(d *Desired) { d.NextServer = "" },
		"DNS that is a name":        func(d *Desired) { d.Subnets[1].DNSServers = []string{"dns.example"} },
		"gateway outside":           func(d *Desired) { d.Subnets[1].Gateway = "203.0.113.1" },
		"pool outside":              func(d *Desired) { d.Subnets[1].Pools[0].Last = "198.51.101.1" },
		"pool backwards":            func(d *Desired) { d.Subnets[1].Pools[0] = Pool{"198.51.100.120", "198.51.100.100"} },
		"reservation MAC":           func(d *Desired) { d.Subnets[1].Reservations[0].MAC = "bc:24:11:00:00" },
		"cidr not a network":        func(d *Desired) { d.Subnets[1].CIDR = "198.51.100.7/24" },
		"IPv6 server identifier":    func(d *Desired) { d.ServerIdentifier = "2001:db8::1" },
	}
	for name, mutate := range cases {
		t.Run(name, func(t *testing.T) {
			d := desired()
			mutate(&d)
			if out, err := Render(d, "d"); err == nil {
				t.Fatalf("rendered:\n%s", out)
			}
		})
	}
}

// A10: Kea's command API is reachable only through its local socket, and the
// only hook is lease_cmds.
func TestRenderExposesNoCommandAPI(t *testing.T) {
	raw, _ := Render(desired(), "d")
	var c config
	_ = json.Unmarshal(raw, &c)
	if c.Dhcp4.ControlSocket != (ctrlSocket{Type: "unix", Name: "kea4-ctrl-socket"}) {
		t.Fatalf("control socket = %+v", c.Dhcp4.ControlSocket)
	}
	if len(c.Dhcp4.HooksLibraries) != 1 || c.Dhcp4.HooksLibraries[0].Library != "libdhcp_lease_cmds.so" {
		t.Fatalf("hooks = %+v", c.Dhcp4.HooksLibraries)
	}
	for _, bad := range []string{"http", "control-agent", "libdhcp_ha", "\"authoritative\""} {
		if strings.Contains(string(raw), bad) {
			t.Fatalf("render contains %q", bad)
		}
	}
}
