package kea

import (
	"bytes"
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/rsa"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/json"
	"encoding/pem"
	"io"
	"math/big"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"
)

func testIdentities(t *testing.T, now time.Time) *Identities {
	t.Helper()
	return &Identities{
		Dir: filepath.Join(t.TempDir(), "apiary-ha"), chown: func(string) error { return nil },
		now: func() time.Time { return now },
	}
}

func haDesired(peerCert string) Desired {
	d := desired()
	d.HA = &HA{
		ThisName: "aaaaaaaa-0000-0000-0000-000000000001", ThisRole: "primary", ThisAddress: "10.0.0.2",
		PeerName: "aaaaaaaa-0000-0000-0000-000000000002", PeerRole: "standby", PeerAddress: "10.0.0.3",
		PeerCert: peerCert, Port: HAPort,
		CertFile: HADir + "/self.crt", KeyFile: HADir + "/self.key", TrustAnchor: HADir + "/peer-0123456789abcdef.crt",
	}
	return d
}

// The HA golden file was checked with kea-dhcp4 -t from Debian trixie's Kea
// 2.6.3 (bridge renamed to one that existed, and the TLS files in place), and
// a pair built from it reached hot-standby and failed over.
func TestRenderHAGolden(t *testing.T) {
	got, err := Render(haDesired(""), "sha256:abc")
	if err != nil {
		t.Fatal(err)
	}
	golden := filepath.Join("testdata", "kea-dhcp4-ha.golden.json")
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
		t.Fatalf("render drifted from the HA golden file; if intended, re-check it with kea-dhcp4 -t and run with -update\n%s", got)
	}
}

// R1, R2: the listener accepts only the pinned partner, and only HA's own
// commands from it, in every HA config rendered.
func TestRenderHALocksTheListenerDown(t *testing.T) {
	got, err := Render(haDesired(""), "sha256:abc")
	if err != nil {
		t.Fatal(err)
	}
	var c struct {
		Dhcp4 struct {
			MT struct {
				Enable bool `json:"enable-multi-threading"`
			} `json:"multi-threading"`
			Hooks []struct {
				Library    string `json:"library"`
				Parameters struct {
					HA []map[string]any `json:"high-availability"`
				} `json:"parameters"`
			} `json:"hooks-libraries"`
		} `json:"Dhcp4"`
	}
	if err := json.Unmarshal(got, &c); err != nil {
		t.Fatal(err)
	}
	if !c.Dhcp4.MT.Enable || len(c.Dhcp4.Hooks) != 2 || c.Dhcp4.Hooks[1].Library != "libdhcp_ha.so" {
		t.Fatalf("hooks = %+v, multi-threading = %v", c.Dhcp4.Hooks, c.Dhcp4.MT.Enable)
	}
	ha := c.Dhcp4.Hooks[1].Parameters.HA[0]
	for k, want := range map[string]any{
		"require-client-certs": true, "restrict-commands": true, "mode": "hot-standby",
		"trust-anchor": HADir + "/peer-0123456789abcdef.crt", "max-unacked-clients": float64(0),
	} {
		if ha[k] != want {
			t.Errorf("%s = %v, want %v", k, ha[k], want)
		}
	}
	peers, _ := ha["peers"].([]any)
	if len(peers) != 2 || !strings.Contains(string(got), `"url": "https://10.0.0.3:8001/"`) {
		t.Fatalf("peers = %v", peers)
	}
}

// R9: what the control plane sends is checked again, and TLS paths that are
// not this host's own HA files are refused.
func TestRenderHARefusesWhatItCannotPlaceSafely(t *testing.T) {
	for name, mut := range map[string]func(*HA){
		"name with a quote":      func(h *HA) { h.PeerName = `x","url":"https://evil/` },
		"same names":             func(h *HA) { h.PeerName = h.ThisName },
		"two primaries":          func(h *HA) { h.PeerRole = "primary" },
		"unknown role":           func(h *HA) { h.ThisRole = "backup" },
		"address not IPv4":       func(h *HA) { h.PeerAddress = "10.0.0.3:9000" },
		"same address":           func(h *HA) { h.PeerAddress = h.ThisAddress },
		"other port":             func(h *HA) { h.Port = 9000 },
		"cert outside the dir":   func(h *HA) { h.CertFile = "/tmp/self.crt" },
		"traversal":              func(h *HA) { h.TrustAnchor = HADir + "/../peer-0123456789abcdef.crt" },
		"key under another name": func(h *HA) { h.KeyFile = HADir + "/other.key" },
		"anchor not a peer file": func(h *HA) { h.TrustAnchor = HADir + "/self.crt" },
		"relative paths": func(h *HA) {
			h.CertFile, h.KeyFile, h.TrustAnchor = "self.crt", "self.key", "peer-0123456789abcdef.crt"
		},
	} {
		d := haDesired("")
		mut(d.HA)
		if _, err := Render(d, "sha256:abc"); err == nil {
			t.Errorf("%s: rendered", name)
		}
	}
}

// R13, R14: the key is the host's own and readable only by root and Kea; the
// identity is kept while good and replaced close to expiry.
func TestIdentityIsMadeOnceKeptAndRenewed(t *testing.T) {
	now := time.Unix(1797117100, 0)
	ids := testIdentities(t, now)
	id, err := ids.Ensure()
	if err != nil {
		t.Fatal(err)
	}
	for path, mode := range map[string]os.FileMode{ids.Dir: 0o750 | os.ModeDir, id.KeyFile: 0o640, id.CertFile: 0o640} {
		st, err := os.Stat(path)
		if err != nil || st.Mode() != mode {
			t.Fatalf("%s: mode %v, want %v (%v)", path, st.Mode(), mode, err)
		}
	}
	if strings.Contains(id.CertPEM, "PRIVATE") {
		t.Fatal("the certificate PEM carries a key")
	}
	again, err := ids.Ensure()
	if err != nil || again.SHA256 != id.SHA256 {
		t.Fatalf("a good identity was replaced: %v", err)
	}

	ids.now = func() time.Time { return now.Add(identityLife - identityRenew + time.Hour) }
	renewed, err := ids.Ensure()
	if err != nil || renewed.SHA256 == id.SHA256 {
		t.Fatalf("an identity inside its last 30 days was kept: %v", err)
	}
}

func TestIdentityWithAMismatchedKeyIsReplaced(t *testing.T) {
	ids := testIdentities(t, time.Now())
	id, err := ids.Ensure()
	if err != nil {
		t.Fatal(err)
	}
	other := testIdentities(t, time.Now())
	oid, _ := other.Ensure()
	key, _ := os.ReadFile(oid.KeyFile)
	if err := os.WriteFile(id.KeyFile, key, 0o640); err != nil {
		t.Fatal(err)
	}
	got, err := ids.Ensure()
	if err != nil || got.SHA256 == id.SHA256 {
		t.Fatalf("a certificate whose key is not on disk was kept: %v", err)
	}
}

func certPEM(t *testing.T, mutate func(tmpl *x509.Certificate) (pub, priv any)) string {
	t.Helper()
	key, _ := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	tmpl := &x509.Certificate{
		SerialNumber: big.NewInt(1), Subject: pkix.Name{CommonName: "x"},
		NotBefore: time.Now().Add(-time.Hour), NotAfter: time.Now().Add(time.Hour),
	}
	var pub, priv any = &key.PublicKey, key
	if mutate != nil {
		if p, k := mutate(tmpl); p != nil {
			pub, priv = p, k
		}
	}
	der, err := x509.CreateCertificate(rand.Reader, tmpl, tmpl, pub, priv)
	if err != nil {
		t.Fatal(err)
	}
	return string(pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der}))
}

// A5: the partner certificate is checked again before it is written.
func TestParseHACertRefusesAnythingButOneSelfSignedP256(t *testing.T) {
	good := certPEM(t, nil)
	if _, err := ParseHACert([]byte(good)); err != nil {
		t.Fatalf("a good certificate: %v", err)
	}
	rsaKey, _ := rsa.GenerateKey(rand.Reader, 2048)
	signer, _ := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	key, _ := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	notSelf := func() string {
		tmpl := &x509.Certificate{SerialNumber: big.NewInt(2), NotBefore: time.Now(), NotAfter: time.Now().Add(time.Hour)}
		der, _ := x509.CreateCertificate(rand.Reader, tmpl, tmpl, &key.PublicKey, signer)
		return string(pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der}))
	}()
	keyDER, _ := x509.MarshalECPrivateKey(key)
	for name, v := range map[string]string{
		"empty":           "",
		"two blocks":      good + good,
		"a key":           string(pem.EncodeToMemory(&pem.Block{Type: "EC PRIVATE KEY", Bytes: keyDER})),
		"cert then key":   good + string(pem.EncodeToMemory(&pem.Block{Type: "EC PRIVATE KEY", Bytes: keyDER})),
		"rsa":             certPEM(t, func(*x509.Certificate) (any, any) { return &rsaKey.PublicKey, rsaKey }),
		"not self-signed": notSelf,
		"a CA": certPEM(t, func(tmpl *x509.Certificate) (any, any) {
			tmpl.IsCA, tmpl.BasicConstraintsValid = true, true
			return nil, nil
		}),
	} {
		if _, err := ParseHACert([]byte(v)); err == nil {
			t.Errorf("%s: accepted", name)
		}
	}
}

// R10: the partner certificate is written under its fingerprint, and the
// old one is removed only once a config naming the new one is serving.
func TestApplyHAKeepsThePeerFileARolledBackConfigNeeds(t *testing.T) {
	h, _, k := newTestHost(t)
	k.running = true
	first := haDesired(certPEM(t, nil))
	first.HA.CertFile, first.HA.KeyFile, first.HA.TrustAnchor = "", "", ""
	if res := h.Apply(context.Background(), first, "sha256:one"); res.Status != StatusOK {
		t.Fatalf("first apply: %+v", res)
	}
	peers, _ := filepath.Glob(filepath.Join(h.ids.Dir, "peer-*.crt"))
	if len(peers) != 1 {
		t.Fatalf("peer files = %v", peers)
	}
	served := MarkerOf(k.serving)
	if served == nil || !bytes.Contains(k.serving, []byte(peers[0])) {
		t.Fatalf("the served config does not pin %s", peers[0])
	}

	second := haDesired(certPEM(t, nil))
	k.failReload = true
	if res := h.Apply(context.Background(), second, "sha256:two"); res.Status != StatusApplyFailed {
		t.Fatalf("second apply: %+v", res)
	}
	if _, err := os.Stat(peers[0]); err != nil {
		t.Fatalf("the peer file the running config pins was removed: %v", err)
	}

	k.failReload = false
	if res := h.Apply(context.Background(), second, "sha256:two"); res.Status != StatusOK {
		t.Fatalf("third apply: %+v", res)
	}
	now, _ := filepath.Glob(filepath.Join(h.ids.Dir, "peer-*.crt"))
	if len(now) != 1 || now[0] == peers[0] {
		t.Fatalf("after a successful apply, peer files = %v", now)
	}
}

// R12: an HA address that is not on this host is refused before Kea is
// touched.
func TestApplyHARefusesAnAddressNotOnThisHost(t *testing.T) {
	h, r, _ := newTestHost(t)
	h.hasAddr = func(string) (bool, error) { return false, nil }
	res := h.Apply(context.Background(), haDesired(certPEM(t, nil)), "sha256:abc")
	if res.Status != StatusHAAddress || !strings.Contains(res.Detail, "10.0.0.2") {
		t.Fatalf("result = %+v", res)
	}
	if r.did("kea-dhcp4 -t") || r.did("systemctl") {
		t.Fatalf("Kea was touched: %v", r.ran)
	}
}

func TestHAStatusReadsKeasOwnState(t *testing.T) {
	h, _, k := newTestHost(t)
	if st, err := h.HAStatus(context.Background()); err != nil || st != (HAStatus{}) {
		t.Fatalf("Kea not running: %+v %v", st, err)
	}
	k.running = true
	k.status = `{"high-availability":[{"ha-mode":"hot-standby","ha-servers":{
		"local":{"role":"standby","state":"partner-down"},
		"remote":{"in-touch":false,"communication-interrupted":true}}}]}`
	st, err := h.HAStatus(context.Background())
	if err != nil || st.State != "partner-down" || st.Role != "standby" || !st.PartnerUnreachable || !st.Serving() {
		t.Fatalf("status = %+v %v", st, err)
	}
	k.status = `{"high-availability":[{"ha-servers":{"local":{"role":"standby","state":"hot-standby"},
		"remote":{"in-touch":true,"communication-interrupted":false}}}]}`
	if st, _ := h.HAStatus(context.Background()); st.PartnerUnreachable || st.Serving() {
		t.Fatalf("a standby in hot-standby: %+v", st)
	}
}

// R6: the probe completes only against a listener presenting exactly the
// pinned certificate, and presents this host's own.
func TestProbePeerPinsThePartner(t *testing.T) {
	mine := testIdentities(t, time.Now())
	myID, err := mine.Ensure()
	if err != nil {
		t.Fatal(err)
	}
	theirs := testIdentities(t, time.Now())
	theirID, _ := theirs.Ensure()
	impostor := testIdentities(t, time.Now())
	impID, _ := impostor.Ensure()

	listener := func(id Identity) (string, int) {
		pair, err := tls.LoadX509KeyPair(id.CertFile, id.KeyFile)
		if err != nil {
			t.Fatal(err)
		}
		pool := x509.NewCertPool()
		pool.AppendCertsFromPEM([]byte(myID.CertPEM))
		srv := httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			body, _ := io.ReadAll(r.Body)
			if !strings.Contains(string(body), "ha-heartbeat") {
				http.Error(w, "unexpected", http.StatusBadRequest)
				return
			}
			_, _ = w.Write([]byte(`[{"result":0,"text":"HA peer status returned.","arguments":{"state":"hot-standby"}}]`))
		}))
		srv.TLS = &tls.Config{
			Certificates: []tls.Certificate{pair}, ClientAuth: tls.RequireAnyClientCert,
			MinVersion: tls.VersionTLS12,
			// VerifyConnection, as the probe itself uses: it runs on resumed
			// sessions too.
			VerifyConnection: func(cs tls.ConnectionState) error {
				block, _ := pem.Decode([]byte(myID.CertPEM))
				if len(cs.PeerCertificates) == 0 || !bytes.Equal(cs.PeerCertificates[0].Raw, block.Bytes) {
					return io.ErrUnexpectedEOF
				}
				return nil
			},
		}
		srv.StartTLS()
		t.Cleanup(srv.Close)
		host, port, _ := net.SplitHostPort(srv.Listener.Addr().String())
		p, _ := strconv.Atoi(port)
		return host, p
	}

	h := &Host{ids: mine}
	addr, port := listener(theirID)
	ha := HA{PeerAddress: addr, Port: port, PeerCert: theirID.CertPEM}
	if err := h.probePeer(context.Background(), ha); err != nil {
		t.Fatalf("the pinned partner: %v", err)
	}

	addr, port = listener(impID)
	ha = HA{PeerAddress: addr, Port: port, PeerCert: theirID.CertPEM}
	if err := h.probePeer(context.Background(), ha); err == nil {
		t.Fatal("a listener presenting another certificate passed the probe")
	}
}
