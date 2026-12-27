package tenant

import (
	"bytes"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/sha256"
	"crypto/x509"
	"encoding/hex"
	"encoding/pem"
	"errors"
	"fmt"
	"time"
)

// The certificates of a Kea HA pair. Each agent makes its own key and reports
// only the certificate; the partner pins it as the one certificate it
// accepts. These checks are the control plane's side of that: what it will
// store, and so hand to a partner to trust.

// DHCPHACertMaxBytes bounds an uploaded certificate. A P-256 certificate is
// about 600 bytes of PEM.
const DHCPHACertMaxBytes = 4096

// dhcpHACertMaxLife is the longest validity accepted. The agent makes five
// years; this leaves room without accepting a certificate made to outlive
// every key rotation anyone will ever do.
const dhcpHACertMaxLife = 10 * 366 * 24 * time.Hour

// ErrBadHACert is a certificate the control plane will not pin.
var ErrBadHACert = errors.New("dhcp: not an HA certificate this server will pin")

// ParseDHCPHACert checks an uploaded HA certificate and returns it re-encoded
// from its DER, with its fingerprint. Exactly one PEM CERTIFICATE block; a
// self-signed ECDSA P-256 certificate that is not a CA, valid now, for at most ten years.
// Anything else — a second block, and above all a private key — is refused
// whole, not filtered out.
func ParseDHCPHACert(certPEM string, now time.Time) (clean, sha string, err error) {
	bad := func(format string, args ...any) (string, string, error) {
		return "", "", fmt.Errorf("%w: %s", ErrBadHACert, fmt.Sprintf(format, args...))
	}
	if len(certPEM) > DHCPHACertMaxBytes {
		return bad("larger than %d bytes", DHCPHACertMaxBytes)
	}
	block, rest := pem.Decode([]byte(certPEM))
	if block == nil || block.Type != "CERTIFICATE" {
		return bad("not a PEM certificate")
	}
	if len(bytes.TrimSpace(rest)) != 0 {
		return bad("more than one PEM block; send the certificate alone")
	}
	cert, err := x509.ParseCertificate(block.Bytes)
	if err != nil {
		return bad("%v", err)
	}
	pub, ok := cert.PublicKey.(*ecdsa.PublicKey)
	if !ok || pub.Curve != elliptic.P256() {
		return bad("the key is not ECDSA P-256")
	}
	// A pinned CA would vouch for every certificate it signs, not just itself.
	if cert.IsCA {
		return bad("it is a CA certificate")
	}
	// CheckSignature on itself rather than CheckSignatureFrom: the latter
	// insists the signer be a CA, and a peer's certificate is not one.
	if err := cert.CheckSignature(cert.SignatureAlgorithm, cert.RawTBSCertificate, cert.Signature); err != nil {
		return bad("not self-signed: %v", err)
	}
	if now.Before(cert.NotBefore) || now.After(cert.NotAfter) {
		return bad("not valid now (valid %s to %s)",
			cert.NotBefore.UTC().Format(time.RFC3339), cert.NotAfter.UTC().Format(time.RFC3339))
	}
	if cert.NotAfter.Sub(cert.NotBefore) > dhcpHACertMaxLife {
		return bad("valid for longer than ten years")
	}
	return string(pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: cert.Raw})), certSHA256(cert.Raw), nil
}

// DHCPHACertSHA256 is the fingerprint of a stored certificate, or "" when
// there is none or it no longer parses.
func DHCPHACertSHA256(certPEM string) string {
	block, _ := pem.Decode([]byte(certPEM))
	if block == nil {
		return ""
	}
	return certSHA256(block.Bytes)
}

func certSHA256(der []byte) string {
	sum := sha256.Sum256(der)
	return hex.EncodeToString(sum[:])
}
