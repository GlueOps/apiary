package kea

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"sort"
	"strings"
	"time"
)

// SocketPath is where the rendered config puts Kea's control socket.
const SocketPath = "/run/kea/" + socketName

// maxResponse bounds what is read back from Kea. A /16 of leases is about
// 20 MB of JSON; anything past this is not a response this agent can use.
const maxResponse = 64 << 20

type response struct {
	Result    int             `json:"result"`
	Text      string          `json:"text"`
	Arguments json.RawMessage `json:"arguments"`
}

// Kea's result codes: 0 success, 3 "empty" (e.g. no leases), anything else
// failure.
const (
	resultSuccess = 0
	resultEmpty   = 3
)

// command sends one command over Kea's local Unix socket. Kea answers once and
// closes the connection, so the response is everything read until EOF.
func command(ctx context.Context, socket, cmd string, args any) (*response, error) {
	var d net.Dialer
	conn, err := d.DialContext(ctx, "unix", socket)
	if err != nil {
		return nil, fmt.Errorf("kea control socket: %w", err)
	}
	defer conn.Close()
	deadline := time.Now().Add(30 * time.Second)
	if dl, ok := ctx.Deadline(); ok && dl.Before(deadline) {
		deadline = dl
	}
	_ = conn.SetDeadline(deadline)

	req := map[string]any{"command": cmd}
	if args != nil {
		req["arguments"] = args
	}
	if err := json.NewEncoder(conn).Encode(req); err != nil {
		return nil, fmt.Errorf("kea %s: send: %w", cmd, err)
	}
	raw, err := io.ReadAll(io.LimitReader(conn, maxResponse+1))
	if err != nil {
		return nil, fmt.Errorf("kea %s: read: %w", cmd, err)
	}
	if len(raw) > maxResponse {
		return nil, fmt.Errorf("kea %s: response larger than %d bytes", cmd, maxResponse)
	}
	var r response
	if err := json.Unmarshal(raw, &r); err != nil {
		return nil, fmt.Errorf("kea %s: %w", cmd, err)
	}
	return &r, nil
}

// Lease is one current lease.
type Lease struct {
	IP        string
	MAC       string
	ClientID  string
	Hostname  string
	State     string // "assigned" or "declined"
	ExpiresAt time.Time
}

// keaLease is a lease as lease4-get-all returns it.
type keaLease struct {
	IP       string `json:"ip-address"`
	HWAddr   string `json:"hw-address"`
	ClientID string `json:"client-id"`
	Hostname string `json:"hostname"`
	State    int    `json:"state"`
	CLTT     int64  `json:"cltt"`
	Valid    int64  `json:"valid-lft"`
}

// maxHostname matches what the control plane keeps.
const maxHostname = 253

// parseLeases keeps the leases that hold an address now: assigned (state 0)
// or declined (state 1), and not yet expired. Expired-reclaimed leases stay
// in Kea's memory for an hour and are not in use.
func parseLeases(r *response, now time.Time) ([]Lease, error) {
	if r.Result == resultEmpty {
		return []Lease{}, nil
	}
	if r.Result != resultSuccess {
		return nil, fmt.Errorf("lease4-get-all: %s", r.Text)
	}
	var args struct {
		Leases []keaLease `json:"leases"`
	}
	if err := json.Unmarshal(r.Arguments, &args); err != nil {
		return nil, fmt.Errorf("lease4-get-all: %w", err)
	}
	out := make([]Lease, 0, len(args.Leases))
	for _, l := range args.Leases {
		state := ""
		switch l.State {
		case 0:
			state = "assigned"
		case 1:
			state = "declined"
		default:
			continue
		}
		expires := time.Unix(l.CLTT+l.Valid, 0).UTC()
		if l.Valid > 0 && !expires.After(now) {
			continue
		}
		out = append(out, Lease{
			IP: l.IP, MAC: l.HWAddr, ClientID: l.ClientID,
			Hostname: sanitizeHostname(l.Hostname), State: state, ExpiresAt: expires,
		})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].IP < out[j].IP })
	return out, nil
}

// sanitizeHostname keeps printable ASCII, without the trailing dot Kea adds
// when it qualifies a name, cut to what the control plane stores. The control
// plane sanitises again: this is only so a report is not refused over one
// long name.
func sanitizeHostname(s string) string {
	s = strings.TrimSuffix(s, ".")
	var b strings.Builder
	for _, r := range s {
		if b.Len() >= maxHostname {
			break
		}
		if r < 0x20 || r > 0x7e {
			b.WriteByte('?')
			continue
		}
		b.WriteRune(r)
	}
	return b.String()
}

// LeasesDigest identifies a lease set by who holds what, ignoring expiry, which
// moves on every renewal and would otherwise make every set look new.
func LeasesDigest(ls []Lease) string {
	h := sha256.New()
	for _, l := range ls {
		fmt.Fprintf(h, "%s|%s|%s|%s|%s\n", l.IP, l.MAC, l.ClientID, l.Hostname, l.State)
	}
	return hex.EncodeToString(h.Sum(nil))
}
