package ipam

import (
	"context"
	"net/http"
	"strings"

	"github.com/danielgtaylor/huma/v2"
	"github.com/google/uuid"

	"github.com/glueops/apiary/internal/models/tenant"
	"github.com/glueops/apiary/internal/repo"
)

type DHCPSetRequest struct {
	ID   string `path:"id" format:"uuid"`
	Body DHCPSettings
}

type DHCPSetServersRequest struct {
	ID   string `path:"id" format:"uuid"`
	Body struct {
		Servers []DHCPServerBody `json:"servers" maxItems:"2" doc:"None, one primary, or a primary and a standby."`
	}
}

type DHCPSubnetSettings struct {
	DNSServers   []string   `json:"dns_servers" minItems:"1" maxItems:"8"`
	LeaseSeconds int        `json:"lease_seconds,omitempty" default:"3600" doc:"One of the list endpoint's lease_options."`
	Pools        []DHCPPool `json:"pools,omitempty" maxItems:"32"`
}

func (s DHCPSubnetSettings) model() tenant.DHCPSubnet {
	out := tenant.DHCPSubnet{LeaseSeconds: s.LeaseSeconds}
	for _, d := range s.DNSServers {
		out.DNSServers = append(out.DNSServers, strings.TrimSpace(d))
	}
	for _, p := range s.Pools {
		out.Pools = append(out.Pools, tenant.DHCPPool{
			First: strings.TrimSpace(p.First), Last: strings.TrimSpace(p.Last),
		})
	}
	return out
}

type DHCPServeBlockRequest struct {
	ID   string `path:"id" format:"uuid"`
	Body DHCPSubnetSettings
}

// registerDHCP mounts the layer that hands a network's addresses out. Its
// routes take the same ids as IPAM's: a network, or a block.
func registerDHCP(hapi huma.API, rt routes) {
	dhcpOp := func(id, method, path, summary, description string) huma.Operation {
		return op(id, "DHCP", method, path, summary, description)
	}

	huma.Register(hapi, dhcpOp("dhcp-set", http.MethodPut, "/dhcp/networks/{id}",
		"Turn DHCP on for a network, or change its settings", "All of its settings, every time."),
		func(ctx context.Context, in *DHCPSetRequest) (*IPAMNetworkResponse, error) {
			return rt.change(ctx, tenant.AuditDHCPUpdate, "settings", func(r *repo.IPAMRepo) (*tenant.IPNetwork, error) {
				return r.SetDHCP(ctx, uuid.MustParse(in.ID), in.Body.model())
			})
		})

	huma.Register(hapi, dhcpOp("dhcp-disable", http.MethodDelete, "/dhcp/networks/{id}", "Turn DHCP off for a network",
		"Refused while a server is assigned or a block is served. The record of the addresses stays."),
		func(ctx context.Context, in *IPAMIDRequest) (*IPAMNetworkResponse, error) {
			return rt.change(ctx, tenant.AuditDHCPUpdate, "off", func(r *repo.IPAMRepo) (*tenant.IPNetwork, error) {
				return r.DisableDHCP(ctx, uuid.MustParse(in.ID))
			})
		})

	huma.Register(hapi, dhcpOp("dhcp-set-servers", http.MethodPut, "/dhcp/networks/{id}/servers",
		"Set which hypervisors run DHCP", "One is a single server; two are a hot-standby pair."),
		func(ctx context.Context, in *DHCPSetServersRequest) (*IPAMNetworkResponse, error) {
			servers := make([]tenant.DHCPServer, 0, len(in.Body.Servers))
			for _, s := range in.Body.Servers {
				id, err := uuid.Parse(s.HypervisorID)
				if err != nil {
					return nil, huma.Error422UnprocessableEntity("invalid hypervisor id")
				}
				servers = append(servers, tenant.DHCPServer{
					HypervisorID: id, Role: s.Role,
					HAAddress: strings.TrimSpace(s.HAAddress), Bridge: strings.TrimSpace(s.Bridge),
					ServerIdentifier: strings.TrimSpace(s.ServerIdentifier), NextServer: strings.TrimSpace(s.NextServer),
				})
			}
			return rt.change(ctx, tenant.AuditDHCPUpdate, "servers", func(r *repo.IPAMRepo) (*tenant.IPNetwork, error) {
				return r.SetServers(ctx, uuid.MustParse(in.ID), servers)
			})
		})

	huma.Register(hapi, dhcpOp("dhcp-serve-block", http.MethodPut, "/dhcp/blocks/{id}",
		"Serve a block with DHCP, or change how", "All of its DHCP settings and pools, every time."),
		func(ctx context.Context, in *DHCPServeBlockRequest) (*IPAMNetworkResponse, error) {
			return rt.change(ctx, tenant.AuditDHCPUpdate, "serve block", func(r *repo.IPAMRepo) (*tenant.IPNetwork, error) {
				return r.ServeBlock(ctx, uuid.MustParse(in.ID), in.Body.model())
			})
		})

	huma.Register(hapi, dhcpOp("dhcp-stop-serving-block", http.MethodDelete, "/dhcp/blocks/{id}", "Stop serving a block with DHCP",
		"Refused while any address in it is a DHCP address. The block and its record stay."),
		func(ctx context.Context, in *IPAMIDRequest) (*IPAMNetworkResponse, error) {
			return rt.change(ctx, tenant.AuditDHCPUpdate, "stop serving block", func(r *repo.IPAMRepo) (*tenant.IPNetwork, error) {
				return r.StopServingBlock(ctx, uuid.MustParse(in.ID))
			})
		})
}
