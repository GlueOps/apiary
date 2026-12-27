// Package ipam exposes IP networks: the public blocks routed to a segment, what
// each address in them is used for, and, as a layer on top, the DHCP that hands
// some of them out.
//
// Nothing here changes a host yet. It is the record an agent will converge on.
package ipam

import (
	"time"

	"context"
	"errors"
	"log/slog"
	"strings"

	"github.com/danielgtaylor/huma/v2"
	"github.com/google/uuid"

	"github.com/glueops/apiary/internal/models/tenant"
	"github.com/glueops/apiary/internal/repo"
)

type IPAMNetworkSettings struct {
	Name        string `json:"name" minLength:"1" maxLength:"100"`
	Description string `json:"description,omitempty" maxLength:"500"`
	Isolated    bool   `json:"isolated,omitempty" doc:"Nobody else is on this segment. Without this, DHCP pools and network boot need the MAC filter."`
	MACPrefix   string `json:"mac_prefix,omitempty" maxLength:"8" example:"02:aa:bb" doc:"The three octets guest MACs start with. DHCP addresses generate theirs from it."`
}

// networkModel is a function rather than a method: Huma cannot describe an
// embedded struct that has methods.
func networkModel(s IPAMNetworkSettings) tenant.IPNetwork {
	return tenant.IPNetwork{
		Name: strings.TrimSpace(s.Name), Description: strings.TrimSpace(s.Description), Isolated: s.Isolated,
		MACPrefix: strings.ToLower(strings.TrimSpace(s.MACPrefix)),
	}
}

type IPAMClusterView struct {
	ID          string `json:"id" format:"uuid"`
	Name        string `json:"name"`
	Hypervisors int    `json:"hypervisors"`
}

// IPAMUsage counts a block's usable addresses once each: used, set aside, or free.
type IPAMUsage struct {
	Usable        int `json:"usable" doc:"Every address but the block's first and last."`
	Gateway       int `json:"gateway"`
	Static        int `json:"static"`
	Held          int `json:"held"`
	Reserved      int `json:"reserved" doc:"DHCP addresses handed to a MAC."`
	ReservedInUse int `json:"reserved_in_use" doc:"Of those, how many a VM has."`
	Pool          int `json:"pool" doc:"What DHCP pools could lease to anyone."`
	PoolLeased    int `json:"pool_leased" doc:"Of the pool, what the primary DHCP server last reported as leased."`
	Free          int `json:"free"`
	Used          int `json:"used" doc:"Gateway, static, reserved addresses a VM has, and leased pool addresses."`
}

func usageView(u tenant.IPBlockUsage) IPAMUsage {
	return IPAMUsage{
		Usable: u.Usable, Gateway: u.Gateway, Static: u.Static, Held: u.Held, Reserved: u.Reserved,
		ReservedInUse: u.ReservedInUse, Pool: u.Pool, PoolLeased: u.PoolLeased, Free: u.Free, Used: u.Used(),
	}
}

func (u *IPAMUsage) add(o IPAMUsage) {
	u.Usable += o.Usable
	u.Gateway += o.Gateway
	u.Static += o.Static
	u.Held += o.Held
	u.Reserved += o.Reserved
	u.ReservedInUse += o.ReservedInUse
	u.Pool += o.Pool
	u.PoolLeased += o.PoolLeased
	u.Free += o.Free
	u.Used += o.Used
}

type IPAMAddressView struct {
	ID         string `json:"id" format:"uuid"`
	IP         string `json:"ip"`
	Kind       string `json:"kind" enum:"dhcp,static,held"`
	MAC        string `json:"mac,omitempty"`
	AssignedTo string `json:"assigned_to,omitempty"`
	InUse      bool   `json:"in_use"`
}

// DHCPLeaseView is a lease the primary DHCP server reported. The hostname is
// what the client said, sanitised: show it as text.
type DHCPLeaseView struct {
	IP        string     `json:"ip"`
	MAC       string     `json:"mac"`
	ClientID  string     `json:"client_id,omitempty" doc:"Option 61, as hex."`
	DUID      string     `json:"duid,omitempty" doc:"The DUID inside an RFC 4361 client identifier, as hex."`
	Hostname  string     `json:"hostname,omitempty"`
	State     string     `json:"state" enum:"assigned,declined"`
	ExpiresAt *time.Time `json:"expires_at,omitempty"`
}

type DHCPPool struct {
	First string `json:"first" maxLength:"15"`
	Last  string `json:"last" maxLength:"15"`
}

type DHCPSubnetView struct {
	KeaID         int        `json:"kea_id"`
	DNSServers    []string   `json:"dns_servers"`
	LeaseSeconds  int        `json:"lease_seconds"`
	RenewSeconds  int        `json:"renew_seconds"`
	RebindSeconds int        `json:"rebind_seconds"`
	Pools         []DHCPPool `json:"pools"`
}

type IPAMBlockView struct {
	ID          string            `json:"id" format:"uuid"`
	CIDR        string            `json:"cidr"`
	Gateway     string            `json:"gateway"`
	Description string            `json:"description,omitempty"`
	Usage       IPAMUsage         `json:"usage"`
	Addresses   []IPAMAddressView `json:"addresses"`
	DHCP        *DHCPSubnetView   `json:"dhcp,omitempty" doc:"How DHCP serves this block. Absent when it does not."`
	Leases      []DHCPLeaseView   `json:"leases" doc:"What the primary DHCP server last reported. See the network's leases_reported_at for how recent."`
}

type DHCPSettings struct {
	Bridge           string `json:"bridge,omitempty" maxLength:"15" default:"vmbr_public" doc:"The host bridge Kea listens on. It needs an IPv4 address of some kind, not necessarily in a served block, or Kea cannot open a socket on it."`
	MACFilter        bool   `json:"mac_filter,omitempty" doc:"Ignore any client whose MAC does not start with the network's prefix."`
	ServerIdentifier string `json:"server_identifier,omitempty" maxLength:"15" doc:"The DHCP server identifier option. Empty lets Kea choose."`
	NextServer       string `json:"next_server,omitempty" maxLength:"15" doc:"Where network boot fetches its file from."`
	BootFile         string `json:"boot_file,omitempty" maxLength:"128" example:"debian-installer/amd64/bootnetx64.efi" doc:"Offered to UEFI x86-64 clients."`
}

func (s DHCPSettings) model() tenant.DHCPService {
	return tenant.DHCPService{
		Bridge: strings.TrimSpace(s.Bridge), MACFilter: s.MACFilter,
		ServerIdentifier: strings.TrimSpace(s.ServerIdentifier),
		NextServer:       strings.TrimSpace(s.NextServer), BootFile: strings.TrimSpace(s.BootFile),
	}
}

type DHCPServerBody struct {
	HypervisorID     string `json:"hypervisor_id" format:"uuid"`
	Role             string `json:"role" enum:"primary,standby"`
	HAAddress        string `json:"ha_address,omitempty" maxLength:"15" doc:"Where the partner reaches this server's HA listener, on TCP 8001. Must be an address on this host. Required for a pair."`
	Bridge           string `json:"bridge,omitempty" maxLength:"15" doc:"Overrides the network's."`
	ServerIdentifier string `json:"server_identifier,omitempty" maxLength:"15" doc:"Overrides the network's."`
	NextServer       string `json:"next_server,omitempty" maxLength:"15" doc:"Overrides the network's."`
}

type DHCPServerView struct {
	DHCPServerBody
	HypervisorName string `json:"hypervisor_name"`

	// What the server's agent last reported.
	Status       string     `json:"status,omitempty" doc:"Empty until the agent reports."`
	StatusDetail string     `json:"status_detail,omitempty"`
	StatusAt     *time.Time `json:"status_at,omitempty" doc:"When the status last changed."`
	InSync       bool       `json:"in_sync" doc:"The agent serves exactly what is desired now. False for a standby until its pair is ready."`

	HAState              string `json:"ha_state,omitempty" doc:"Kea's HA state on this server, e.g. hot-standby or partner-down. Absent when not running in a pair."`
	HAPartnerUnreachable bool   `json:"ha_partner_unreachable" doc:"This server's Kea cannot reach its partner's HA listener."`
	HACertReported       bool   `json:"ha_cert_reported" doc:"This server's agent has reported its HA certificate. A pair runs once both have."`
}

type IPAMNetworkView struct {
	IPAMNetworkSettings
	ID               string            `json:"id" format:"uuid"`
	Clusters         []IPAMClusterView `json:"clusters"`
	Blocks           []IPAMBlockView   `json:"blocks"`
	Usage            IPAMUsage         `json:"usage" doc:"Every block's, added up."`
	DHCP             *DHCPSettings     `json:"dhcp,omitempty" doc:"Absent when DHCP is off on this network."`
	DHCPServers      []DHCPServerView  `json:"dhcp_servers"`
	LeasesReportedAt *time.Time        `json:"leases_reported_at,omitempty" doc:"When the primary last reported its leases. Absent when it never has."`
	Warnings         []string          `json:"warnings"`
}

func toView(n tenant.IPNetwork, counts map[uuid.UUID]int) IPAMNetworkView {
	v := IPAMNetworkView{
		ID: n.ID.String(),
		IPAMNetworkSettings: IPAMNetworkSettings{
			Name: n.Name, Description: n.Description, Isolated: n.Isolated, MACPrefix: n.MACPrefix,
		},
		Clusters: []IPAMClusterView{}, Blocks: []IPAMBlockView{}, DHCPServers: []DHCPServerView{},
		LeasesReportedAt: n.LeasesReportedAt,
	}
	total := 0
	for _, c := range n.Clusters {
		cv := IPAMClusterView{ID: c.HiveID.String(), Hypervisors: counts[c.HiveID]}
		if c.Hive != nil {
			cv.Name = c.Hive.Name
		}
		total += cv.Hypervisors
		v.Clusters = append(v.Clusters, cv)
	}
	if d := n.DHCP; d != nil {
		v.DHCP = &DHCPSettings{
			Bridge: d.Bridge, MACFilter: d.MACFilter, ServerIdentifier: d.ServerIdentifier,
			NextServer: d.NextServer, BootFile: d.BootFile,
		}
	}
	for _, s := range n.DHCPServers {
		sv := DHCPServerView{DHCPServerBody: DHCPServerBody{
			HypervisorID: s.HypervisorID.String(), Role: s.Role, HAAddress: s.HAAddress,
			Bridge: s.Bridge, ServerIdentifier: s.ServerIdentifier, NextServer: s.NextServer,
		},
			Status: s.Status, StatusDetail: s.StatusDetail, StatusAt: s.StatusAt,
			HAState: s.HAState, HAPartnerUnreachable: s.HAPartnerUnreachable,
			HACertReported: s.HACert != "",
		}
		if s.AppliedDigest != "" {
			// A standby has desired state only once its pair is ready, the same
			// rule the agent is given it by.
			d, err := tenant.BuildDHCPDesired(&n, &s)
			if err == nil && (s.Role == tenant.DHCPRolePrimary || d.HA != nil) {
				sv.InSync = s.AppliedDigest == d.Digest()
			}
		}
		if h := s.Hypervisor; h != nil {
			sv.HypervisorName = h.Address
			if h.Name != nil {
				sv.HypervisorName = *h.Name
			}
		}
		v.DHCPServers = append(v.DHCPServers, sv)
	}
	for i := range n.Blocks {
		b := &n.Blocks[i]
		bv := IPAMBlockView{
			ID: b.ID.String(), CIDR: b.CIDR, Gateway: b.Gateway, Description: b.Description,
			Usage: usageView(tenant.BlockUsage(b)), Addresses: []IPAMAddressView{},
			Leases: []DHCPLeaseView{},
		}
		for _, l := range b.Leases {
			bv.Leases = append(bv.Leases, DHCPLeaseView{
				IP: l.IP, MAC: l.MAC, ClientID: l.ClientID, DUID: l.DUID,
				Hostname: l.Hostname, State: l.State, ExpiresAt: l.ExpiresAt,
			})
		}
		for _, a := range b.Addresses {
			bv.Addresses = append(bv.Addresses, IPAMAddressView{
				ID: a.ID.String(), IP: a.IP, Kind: a.Kind, MAC: a.MAC, AssignedTo: a.AssignedTo, InUse: a.InUse,
			})
		}
		if s := b.DHCP; s != nil {
			renew, rebind := tenant.DHCPTimers(s.LeaseSeconds)
			sv := &DHCPSubnetView{
				KeaID: s.KeaID, DNSServers: s.DNSServers, LeaseSeconds: s.LeaseSeconds,
				RenewSeconds: renew, RebindSeconds: rebind, Pools: []DHCPPool{},
			}
			for _, p := range s.Pools {
				sv.Pools = append(sv.Pools, DHCPPool{First: p.First, Last: p.Last})
			}
			bv.DHCP = sv
		}
		v.Usage.add(bv.Usage)
		v.Blocks = append(v.Blocks, bv)
	}
	v.Warnings = tenant.IPWarnings(&n, total)
	return v
}

// mapErr gives a refusal the status it deserves: what an operator typed is a
// 422 and what another row rules out is a 409. Neither is a 500.
func mapErr(ctx context.Context, err error) error {
	var invalid *tenant.IPInvalidError
	var status huma.StatusError
	switch {
	case errors.As(err, &status):
		return err
	case errors.As(err, &invalid):
		return huma.Error422UnprocessableEntity(invalid.Msg)
	case errors.Is(err, repo.ErrIPConflict):
		return huma.Error409Conflict(err.Error())
	case errors.Is(err, repo.ErrIPNotFound):
		return huma.Error404NotFound("no such network, block or address")
	default:
		slog.ErrorContext(ctx, "ipam operation failed", "error", err)
		return huma.Error500InternalServerError("ipam operation failed")
	}
}
