package tenant

import (
	"encoding/hex"
	"net"
	"strings"
)

// MaxLeaseHostname is the longest hostname kept, which is a DNS name's limit.
const MaxLeaseHostname = 253

// SanitizeLeaseHostname makes a client-supplied hostname safe to store and
// show. Anything outside printable ASCII becomes '?', and the result is cut to
// MaxLeaseHostname bytes.
//
// Whatever a DHCP client puts in option 12 reaches an operator's screen, and
// the agent's own sanitising is not relied on: the agent is on the far side of
// the trust boundary.
func SanitizeLeaseHostname(s string) string {
	var b strings.Builder
	for _, r := range s {
		if b.Len() >= MaxLeaseHostname {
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

// NormalizeLeaseMAC returns mac as six lowercase colon-separated octets, or ""
// when it is not a 48-bit hardware address.
func NormalizeLeaseMAC(mac string) string {
	hw, err := net.ParseMAC(strings.TrimSpace(mac))
	if err != nil || len(hw) != 6 {
		return ""
	}
	return hw.String()
}

// NormalizeClientID returns option 61 as lowercase hex without separators, or
// "" when it is not hex. Kea reports it as colon-separated octets.
func NormalizeClientID(id string) (string, bool) {
	id = strings.ToLower(strings.ReplaceAll(strings.TrimSpace(id), ":", ""))
	if id == "" {
		return "", true
	}
	if len(id) > 510 {
		return "", false
	}
	if _, err := hex.DecodeString(id); err != nil {
		return "", false
	}
	return id, true
}

// DUIDFromClientID is the DUID inside an RFC 4361 client identifier — type
// 255, a four-byte IAID, then the DUID — or "" for any other kind. clientID is
// what NormalizeClientID returns.
func DUIDFromClientID(clientID string) string {
	raw, err := hex.DecodeString(clientID)
	if err != nil || len(raw) <= 5 || raw[0] != 0xff {
		return ""
	}
	duid := raw[5:]
	if len(duid) > 130 {
		return ""
	}
	return hex.EncodeToString(duid)
}
