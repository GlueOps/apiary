package jobs

import (
	"net/netip"
	"strings"

	"gorm.io/gorm"

	"github.com/glueops/apiary/internal/models/tenant"
)

// SSHAddresses is every address the control plane may reach a machine on, in
// the order to try them, joined for NewSSHRunner.
//
//  1. the operator's management address, when set — the one an operator has
//     said is right beats anything inferred;
//  2. the recorded address — what onboarding used, or what the agent dialled
//     out from;
//  3. the addresses the machine's agent reports on its own interfaces, IPv4
//     first.
//
// IPv4 before IPv6 because the failure this fixes is a control plane that can
// only reach IPv4 (a Coolify host with no IPv6 egress) holding a dual-stack
// host recorded by its IPv6; the reverse case costs one fast "network is
// unreachable" per connection.
func SSHAddresses(tx *gorm.DB, hv tenant.Hypervisor) string {
	var out []string
	seen := map[string]bool{}
	add := func(a string) {
		a = strings.TrimSpace(a)
		if a == "" || seen[a] {
			return
		}
		seen[a] = true
		out = append(out, a)
	}
	add(hv.ManagementAddress)
	add(hv.Address)
	if hv.BeeID != nil && tx != nil {
		var bee tenant.Bee
		if err := tx.Select("observed_addresses").First(&bee, "id = ?", *hv.BeeID).Error; err == nil {
			var v6 []string
			for _, a := range bee.ObservedAddresses {
				if ip, err := netip.ParseAddr(a); err == nil && ip.Is6() {
					v6 = append(v6, a)
					continue
				}
				add(a)
			}
			for _, a := range v6 {
				add(a)
			}
		}
	}
	return strings.Join(out, ",")
}
