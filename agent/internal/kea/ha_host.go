package kea

import (
	"bytes"
	"context"
	"crypto/tls"
	"crypto/x509"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"strconv"
	"time"
)

// HAStatus is Kea's HA state on this host.
type HAStatus struct {
	// State is Kea's own name for it, e.g. hot-standby or partner-down; ""
	// when Kea is not running in a pair, or not running.
	State string
	Role  string
	// PartnerUnreachable is whether Kea cannot reach its partner's listener.
	PartnerUnreachable bool
}

// Serving reports whether this server is the one answering clients: the
// primary of a healthy pair, or either server once it has declared its
// partner down.
func (s HAStatus) Serving() bool {
	return s.State == "partner-down" || (s.State == "hot-standby" && s.Role == "primary")
}

// HAStatus reads Kea's HA state over the local control socket. A Kea that is
// not running, or runs no HA, is a zero status and no error.
func (h *Host) HAStatus(ctx context.Context) (HAStatus, error) {
	r, err := h.command(ctx, h.Socket, "status-get", nil)
	if err != nil || r.Result != resultSuccess {
		return HAStatus{}, nil //nolint:nilerr // not running is a state, not a failure
	}
	var args struct {
		HighAvailability []struct {
			Servers struct {
				Local struct {
					Role  string `json:"role"`
					State string `json:"state"`
				} `json:"local"`
				Remote struct {
					InTouch     bool `json:"in-touch"`
					Interrupted bool `json:"communication-interrupted"`
				} `json:"remote"`
			} `json:"ha-servers"`
		} `json:"high-availability"`
	}
	if err := json.Unmarshal(r.Arguments, &args); err != nil {
		return HAStatus{}, fmt.Errorf("kea status-get: %w", err)
	}
	if len(args.HighAvailability) == 0 {
		return HAStatus{}, nil
	}
	s := args.HighAvailability[0].Servers
	return HAStatus{
		State: s.Local.State, Role: s.Local.Role,
		PartnerUnreachable: s.Remote.Interrupted || !s.Remote.InTouch,
	}, nil
}

// ProbePeer asks the partner's HA listener for its heartbeat, over the same
// mutual TLS Kea uses: this host's certificate as the client's, and only the
// pinned partner certificate accepted as the server's. Success means both the
// path and the pin work, which is exactly what a standby must know before it
// runs: Kea on its own goes to partner-down when it starts unable to reach
// its partner, and then two servers serve one segment.
func (h *Host) ProbePeer(ctx context.Context, ha HA) error {
	return h.probe(ctx, ha)
}

// haProbeTimeout bounds one probe. The listener answers a heartbeat at once.
const haProbeTimeout = 5 * time.Second

func (h *Host) probePeer(ctx context.Context, ha HA) error {
	peer, err := ParseHACert([]byte(ha.PeerCert))
	if err != nil {
		return fmt.Errorf("the partner's certificate: %w", err)
	}
	addr, err := ipv4(ha.PeerAddress)
	if err != nil {
		return err
	}
	id, err := h.ids.Ensure()
	if err != nil {
		return err
	}
	pair, err := tls.LoadX509KeyPair(id.CertFile, id.KeyFile)
	if err != nil {
		return fmt.Errorf("this host's HA certificate: %w", err)
	}
	// The pin is the trust store: the only root is the partner's own
	// certificate, which is not a CA, so nothing but that certificate
	// verifies. ServerName is the fixed name every agent puts in its
	// certificate, not the address, which an operator may change.
	roots := x509.NewCertPool()
	roots.AddCert(peer)
	tlsConf := &tls.Config{
		MinVersion:   tls.VersionTLS12,
		Certificates: []tls.Certificate{pair},
		RootCAs:      roots,
		ServerName:   identityCN,
	}
	client := &http.Client{
		Timeout: haProbeTimeout,
		Transport: &http.Transport{
			TLSClientConfig: tlsConf, DisableKeepAlives: true,
			// Straight to the partner: a host proxy setting must not route
			// HA traffic.
			Proxy: nil,
		},
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}
	url := "https://" + net.JoinHostPort(addr, strconv.Itoa(ha.Port)) + "/"
	body := []byte(`{"command":"ha-heartbeat","service":["dhcp4"]}`)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("the partner's HA listener at %s: %w", url, err)
	}
	defer resp.Body.Close()
	raw, err := io.ReadAll(io.LimitReader(resp.Body, 64<<10))
	if err != nil {
		return fmt.Errorf("the partner's HA listener at %s: %w", url, err)
	}
	var out []response
	if err := json.Unmarshal(raw, &out); err != nil || len(out) == 0 {
		return fmt.Errorf("the partner's HA listener at %s answered %s", url, resp.Status)
	}
	if out[0].Result != resultSuccess {
		return fmt.Errorf("the partner's HA listener at %s: %s", url, out[0].Text)
	}
	return nil
}

// addrOnHost reports whether ip is assigned to an interface of this host:
// Kea binds its HA listener to it, and fails to start when it is not.
func addrOnHost(ip string) (bool, error) {
	want := net.ParseIP(ip)
	if want == nil {
		return false, fmt.Errorf("%q is not an address", ip)
	}
	addrs, err := net.InterfaceAddrs()
	if err != nil {
		return false, err
	}
	for _, a := range addrs {
		if n, ok := a.(*net.IPNet); ok && n.IP.Equal(want) {
			return true, nil
		}
	}
	return false, nil
}
