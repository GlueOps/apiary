package tenant

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"encoding/pem"
	"errors"
	"math/big"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
)

var haNow = time.Unix(1797117100, 0)

type certOpts struct {
	pub, priv           any
	signer              any // signs instead of priv, making it not self-signed
	notBefore, notAfter time.Time
	ca                  bool
}

func makeHACert(t *testing.T, o certOpts) string {
	t.Helper()
	if o.pub == nil {
		key, _ := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
		o.pub, o.priv = &key.PublicKey, key
	}
	if o.signer == nil {
		o.signer = o.priv
	}
	if o.notBefore.IsZero() {
		o.notBefore, o.notAfter = haNow.Add(-time.Hour), haNow.Add(5*365*24*time.Hour)
	}
	tmpl := &x509.Certificate{SerialNumber: big.NewInt(7), NotBefore: o.notBefore, NotAfter: o.notAfter,
		IsCA: o.ca, BasicConstraintsValid: true}
	der, err := x509.CreateCertificate(rand.Reader, tmpl, tmpl, o.pub, o.signer)
	if err != nil {
		t.Fatal(err)
	}
	return string(pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der}))
}

func TestParseDHCPHACertAcceptsWhatTheAgentMakes(t *testing.T) {
	in := makeHACert(t, certOpts{})
	clean, sha, err := ParseDHCPHACert("\n"+in+"\n", haNow)
	if err != nil {
		t.Fatal(err)
	}
	if clean != in || len(sha) != 64 || DHCPHACertSHA256(clean) != sha {
		t.Fatalf("clean %q sha %q", clean, sha)
	}
}

// R3, R5: anything but one self-signed P-256 certificate, valid now and for
// at most ten years, is refused whole — a private key above all.
func TestParseDHCPHACertRefuses(t *testing.T) {
	key, _ := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	other, _ := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	rsaKey, _ := rsa.GenerateKey(rand.Reader, 2048)
	p384, _ := ecdsa.GenerateKey(elliptic.P384(), rand.Reader)
	keyDER, _ := x509.MarshalECPrivateKey(key)
	keyPEM := string(pem.EncodeToMemory(&pem.Block{Type: "EC PRIVATE KEY", Bytes: keyDER}))
	good := makeHACert(t, certOpts{})

	for name, v := range map[string]string{
		"empty":           "",
		"not PEM":         "hello",
		"a private key":   keyPEM,
		"cert and key":    good + keyPEM,
		"key and cert":    keyPEM + good,
		"two certs":       good + good,
		"oversized":       good + strings.Repeat(" ", DHCPHACertMaxBytes),
		"RSA":             makeHACert(t, certOpts{pub: &rsaKey.PublicKey, priv: rsaKey}),
		"P-384":           makeHACert(t, certOpts{pub: &p384.PublicKey, priv: p384}),
		"a CA":            makeHACert(t, certOpts{ca: true}),
		"not self-signed": makeHACert(t, certOpts{pub: &key.PublicKey, priv: key, signer: other}),
		"expired": makeHACert(t, certOpts{
			notBefore: haNow.Add(-48 * time.Hour), notAfter: haNow.Add(-time.Hour),
		}),
		"not yet valid": makeHACert(t, certOpts{
			notBefore: haNow.Add(time.Hour), notAfter: haNow.Add(48 * time.Hour),
		}),
		"eleven years": makeHACert(t, certOpts{
			notBefore: haNow.Add(-time.Hour), notAfter: haNow.Add(11 * 366 * 24 * time.Hour),
		}),
	} {
		if _, _, err := ParseDHCPHACert(v, haNow); !errors.Is(err, ErrBadHACert) {
			t.Errorf("%s: err = %v, want ErrBadHACert", name, err)
		}
	}
}

func haPair(t *testing.T, primaryCert, standbyCert string) (*IPNetwork, *DHCPServer, *DHCPServer) {
	t.Helper()
	n := isolatedNetwork()
	p := DHCPServer{HypervisorID: uuid.New(), NetworkID: n.ID, Role: DHCPRolePrimary, HAAddress: "10.1.0.1", HACert: primaryCert}
	s := DHCPServer{HypervisorID: uuid.New(), NetworkID: n.ID, Role: DHCPRoleStandby, HAAddress: "10.1.0.2", HACert: standbyCert}
	n.DHCPServers = []DHCPServer{p, s}
	return n, &n.DHCPServers[0], &n.DHCPServers[1]
}

// R7: HA only when both certificates are in.
func TestBuildDHCPDesiredPairsOnlyWithBothCertificates(t *testing.T) {
	pc, sc := makeHACert(t, certOpts{}), makeHACert(t, certOpts{})
	for name, certs := range map[string][2]string{
		"neither": {"", ""}, "primary only": {pc, ""}, "standby only": {"", sc},
	} {
		n, p, _ := haPair(t, certs[0], certs[1])
		d, err := BuildDHCPDesired(n, p)
		if err != nil || d.HA != nil {
			t.Errorf("%s: HA = %+v, err %v", name, d.HA, err)
		}
	}

	n, p, s := haPair(t, pc, sc)
	dp, err := BuildDHCPDesired(n, p)
	if err != nil {
		t.Fatal(err)
	}
	ds, err := BuildDHCPDesired(n, s)
	if err != nil {
		t.Fatal(err)
	}
	if dp.HA == nil || ds.HA == nil {
		t.Fatal("a ready pair has no HA")
	}
	if dp.HA.PeerCert != sc || ds.HA.PeerCert != pc || dp.HA.ThisName != ds.HA.PeerName ||
		dp.HA.ThisCertSHA256 != DHCPHACertSHA256(pc) || dp.HA.Port != DHCPHAPort ||
		dp.HA.ThisRole != DHCPRolePrimary || ds.HA.ThisRole != DHCPRoleStandby {
		t.Fatalf("halves do not mirror: %+v %+v", dp.HA, ds.HA)
	}
	// The same network, so everything but HA is the same.
	dp.HA, ds.HA = nil, nil
	if dp.Digest() != ds.Digest() {
		t.Fatal("primary and standby are not serving the same thing")
	}
}
