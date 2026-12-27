package fleet

import "testing"

func TestValidManagementAddress(t *testing.T) {
	for _, ok := range []string{"", "10.0.0.3", "2a01:4f9:2a:1be0::2", "hv03.mgmt.example.net", "hv03"} {
		if !validManagementAddress(ok) {
			t.Errorf("refused %q", ok)
		}
	}
	// A port, a list, a URL, whitespace or a bad label is a silently wrong target.
	for _, bad := range []string{"10.0.0.3:22", "a,b", "ssh://hv03", "hv 03", "-hv03", "hv03-.x", ".", "a..b"} {
		if validManagementAddress(bad) {
			t.Errorf("accepted %q", bad)
		}
	}
}
