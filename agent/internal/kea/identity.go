package kea

import (
	"bytes"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha256"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/hex"
	"encoding/pem"
	"errors"
	"fmt"
	"io/fs"
	"math/big"
	"os"
	"path/filepath"
	"time"
)

// The HA peers of a pair authenticate each other with self-signed
// certificates, each pinning the other's as its only trust anchor. Kea 2.6's
// HA listener has no login of its own, so this is the only gate on it.
//
// The key is made here and never leaves this host: the control plane is sent
// the certificate, and hands it to the partner. There is no CA anywhere, so
// there is no signing key whose theft would let someone impersonate a peer.

const (
	// HADir holds this host's HA key and certificate and the pinned partner
	// certificate. Under /etc/kea, where Kea's AppArmor profile lets it read.
	HADir = "/etc/kea/apiary-ha"

	identityCN = "apiary-dhcp-ha"
	// identityLife is how long a certificate is made for, and identityRenew
	// how close to the end a new one is made. Pinning, not expiry, is what
	// trusts a peer; the limit only bounds how long a stolen key stays useful.
	identityLife  = 5 * 365 * 24 * time.Hour
	identityRenew = 30 * 24 * time.Hour
)

// Identity is this host's HA certificate.
type Identity struct {
	CertPEM  string
	CertFile string
	KeyFile  string
	// SHA256 is of the certificate's DER, hex: what the control plane
	// compares to decide whether it holds the current one.
	SHA256 string
}

// Identities makes and keeps this host's HA key and certificate.
type Identities struct {
	Dir   string
	chown func(path string) error
	now   func() time.Time
}

// NewIdentities is the HA identity as Debian's Kea will read it.
func NewIdentities() *Identities {
	return &Identities{Dir: HADir, chown: chownToKea, now: time.Now}
}

// Ensure returns this host's identity, making a new one when there is none,
// it does not parse, the key does not match, or it is close to expiring.
func (i *Identities) Ensure() (Identity, error) {
	id := Identity{
		CertFile: filepath.Join(i.Dir, "self.crt"),
		KeyFile:  filepath.Join(i.Dir, "self.key"),
	}
	certPEM, err := os.ReadFile(id.CertFile)
	if err == nil {
		keyPEM, kerr := os.ReadFile(id.KeyFile)
		if kerr == nil {
			if der, ok := i.usable(certPEM, keyPEM); ok {
				id.CertPEM = string(certPEM)
				id.SHA256 = fingerprint(der)
				return id, nil
			}
		}
	} else if !errors.Is(err, fs.ErrNotExist) {
		return Identity{}, fmt.Errorf("HA certificate: %w", err)
	}

	certPEM, keyPEM, der, err := i.generate()
	if err != nil {
		return Identity{}, err
	}
	if err := i.ensureDir(); err != nil {
		return Identity{}, err
	}
	// Key first: a certificate on disk with no matching key is replaced on the
	// next call, and so is the reverse, but writing the key first means the
	// pair Kea is told about is never half new.
	if err := writeAtomic(id.KeyFile, keyPEM, i.chown); err != nil {
		return Identity{}, fmt.Errorf("HA key: %w", err)
	}
	if err := writeAtomic(id.CertFile, certPEM, i.chown); err != nil {
		return Identity{}, fmt.Errorf("HA certificate: %w", err)
	}
	id.CertPEM = string(certPEM)
	id.SHA256 = fingerprint(der)
	return id, nil
}

// usable reports whether a certificate and key on disk can be kept.
func (i *Identities) usable(certPEM, keyPEM []byte) ([]byte, bool) {
	cert, err := ParseHACert(certPEM)
	if err != nil {
		return nil, false
	}
	if i.now().Add(identityRenew).After(cert.NotAfter) {
		return nil, false
	}
	if cert.VerifyHostname(identityCN) != nil {
		return nil, false
	}
	block, _ := pem.Decode(keyPEM)
	if block == nil {
		return nil, false
	}
	key, err := x509.ParseECPrivateKey(block.Bytes)
	if err != nil {
		return nil, false
	}
	pub, ok := cert.PublicKey.(*ecdsa.PublicKey)
	if !ok || !pub.Equal(&key.PublicKey) {
		return nil, false
	}
	return cert.Raw, true
}

func (i *Identities) generate() (certPEM, keyPEM, der []byte, err error) {
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		return nil, nil, nil, fmt.Errorf("HA key: %w", err)
	}
	serial, err := rand.Int(rand.Reader, new(big.Int).Lsh(big.NewInt(1), 127))
	if err != nil {
		return nil, nil, nil, fmt.Errorf("HA certificate serial: %w", err)
	}
	now := i.now()
	tmpl := &x509.Certificate{
		SerialNumber: serial,
		Subject:      pkix.Name{CommonName: identityCN},
		// An hour back, for a partner whose clock is a little behind.
		NotBefore: now.Add(-time.Hour),
		NotAfter:  now.Add(identityLife),
		// Both: each peer is a TLS server to its partner and a client of it.
		KeyUsage:    x509.KeyUsageDigitalSignature,
		ExtKeyUsage: []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth, x509.ExtKeyUsageClientAuth},
		// A fixed name, for the probe's own TLS verification. Kea does not
		// match a peer's name or address, and an address baked in here would
		// go stale when an operator moves the HA address.
		DNSNames:              []string{identityCN},
		BasicConstraintsValid: true,
	}
	der, err = x509.CreateCertificate(rand.Reader, tmpl, tmpl, &key.PublicKey, key)
	if err != nil {
		return nil, nil, nil, fmt.Errorf("HA certificate: %w", err)
	}
	keyDER, err := x509.MarshalECPrivateKey(key)
	if err != nil {
		return nil, nil, nil, fmt.Errorf("HA key: %w", err)
	}
	return pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der}),
		pem.EncodeToMemory(&pem.Block{Type: "EC PRIVATE KEY", Bytes: keyDER}), der, nil
}

// ensureDir makes HADir root:_kea 0750: Kea reads the key through the group,
// and nothing else on the host reads it at all.
func (i *Identities) ensureDir() error {
	if err := os.MkdirAll(i.Dir, 0o750); err != nil {
		return fmt.Errorf("HA directory: %w", err)
	}
	if err := os.Chmod(i.Dir, 0o750); err != nil { //nolint:gosec // Kea (group _kea) must traverse it to read the key
		return fmt.Errorf("HA directory: %w", err)
	}
	return i.chown(i.Dir)
}

// PeerCertFile writes the partner's certificate where Kea will read it, and
// returns the path. The name carries the certificate's fingerprint, so a
// config that is rolled back still points at the certificate it was
// validated with.
func (i *Identities) PeerCertFile(certPEM string) (string, error) {
	cert, err := ParseHACert([]byte(certPEM))
	if err != nil {
		return "", fmt.Errorf("the partner's HA certificate: %w", err)
	}
	if err := i.ensureDir(); err != nil {
		return "", err
	}
	path := filepath.Join(i.Dir, "peer-"+fingerprint(cert.Raw)[:16]+".crt")
	// Re-encoded from the parsed DER: whatever else was in the PEM the control
	// plane sent never reaches Kea.
	clean := pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: cert.Raw})
	if old, err := os.ReadFile(path); err == nil && bytes.Equal(old, clean) {
		return path, nil
	}
	return path, writeAtomic(path, clean, i.chown)
}

// PrunePeerCerts removes partner certificates other than keep, once a config
// naming keep is the one Kea runs.
func (i *Identities) PrunePeerCerts(keep string) {
	old, _ := filepath.Glob(filepath.Join(i.Dir, "peer-*.crt"))
	for _, p := range old {
		if p != keep {
			_ = os.Remove(p)
		}
	}
}

// ParseHACert accepts exactly one PEM certificate that could be a peer's: a
// self-signed, non-CA ECDSA P-256 certificate. Anything else in the PEM is refused.
func ParseHACert(certPEM []byte) (*x509.Certificate, error) {
	block, rest := pem.Decode(certPEM)
	if block == nil || block.Type != "CERTIFICATE" {
		return nil, errors.New("not a PEM certificate")
	}
	if len(bytes.TrimSpace(rest)) != 0 {
		return nil, errors.New("more than one PEM block")
	}
	cert, err := x509.ParseCertificate(block.Bytes)
	if err != nil {
		return nil, err
	}
	pub, ok := cert.PublicKey.(*ecdsa.PublicKey)
	if !ok || pub.Curve != elliptic.P256() {
		return nil, errors.New("not an ECDSA P-256 key")
	}
	// A pinned CA would vouch for every certificate it signs, not just itself.
	if cert.IsCA {
		return nil, errors.New("a CA certificate")
	}
	// CheckSignature, not CheckSignatureFrom: the latter refuses any parent
	// that is not a CA, and a peer's certificate deliberately is not one.
	if err := cert.CheckSignature(cert.SignatureAlgorithm, cert.RawTBSCertificate, cert.Signature); err != nil {
		return nil, fmt.Errorf("not self-signed: %w", err)
	}
	return cert, nil
}

func fingerprint(der []byte) string {
	sum := sha256.Sum256(der)
	return hex.EncodeToString(sum[:])
}

// writeAtomic writes data root:_kea 0640 by a rename, so Kea never reads half
// a file.
func writeAtomic(path string, data []byte, chown func(string) error) error {
	f, err := os.CreateTemp(filepath.Dir(path), "."+filepath.Base(path)+".*")
	if err != nil {
		return err
	}
	name := f.Name()
	_, werr := f.Write(data)
	cerr := f.Close()
	if err := errors.Join(werr, cerr, os.Chmod(name, 0o640), chown(name)); err != nil { //nolint:gosec // Kea reads it through the group
		_ = os.Remove(name)
		return err
	}
	if err := os.Rename(name, path); err != nil {
		_ = os.Remove(name)
		return err
	}
	return nil
}
