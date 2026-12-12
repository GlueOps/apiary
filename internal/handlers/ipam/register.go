package ipam

import (
	"context"
	"log/slog"
	"net/http"
	"strings"

	"github.com/danielgtaylor/huma/v2"
	"github.com/google/uuid"
	"gorm.io/gorm"

	"github.com/glueops/apiary/internal/apimiddleware"
	"github.com/glueops/apiary/internal/app"
	"github.com/glueops/apiary/internal/handlers/fleet"
	"github.com/glueops/apiary/internal/models/control"
	"github.com/glueops/apiary/internal/models/tenant"
	"github.com/glueops/apiary/internal/repo"
)

type IPAMIDRequest struct {
	ID string `path:"id" format:"uuid"`
}

type IPAMListResponse struct {
	Body struct {
		Networks     []IPAMNetworkView `json:"networks"`
		LeaseOptions []int             `json:"lease_options" doc:"The DHCP lease times on offer, in seconds."`
	}
}

// Every change answers with the whole network, because a change to one part can
// move the usage or add a warning about another.
type IPAMNetworkResponse struct{ Body IPAMNetworkView }

type IPAMCreateNetworkRequest struct{ Body IPAMNetworkSettings }

type IPAMUpdateNetworkRequest struct {
	ID   string `path:"id" format:"uuid"`
	Body IPAMNetworkSettings
}

type IPAMSetClustersRequest struct {
	ID   string `path:"id" format:"uuid"`
	Body struct {
		ClusterIDs []string `json:"cluster_ids" maxItems:"100"`
	}
}

type IPAMBlockSettings struct {
	Gateway     string `json:"gateway" maxLength:"15"`
	Description string `json:"description,omitempty" maxLength:"500"`
}

func blockModel(s IPAMBlockSettings) tenant.IPBlock {
	return tenant.IPBlock{Gateway: strings.TrimSpace(s.Gateway), Description: strings.TrimSpace(s.Description)}
}

type IPAMAddBlockRequest struct {
	ID   string `path:"id" format:"uuid"`
	Body struct {
		IPAMBlockSettings
		CIDR string `json:"cidr" maxLength:"18" example:"203.0.113.0/24"`
	}
}

type IPAMUpdateBlockRequest struct {
	ID   string `path:"id" format:"uuid"`
	Body IPAMBlockSettings
}

type IPAMAddAddressesRequest struct {
	ID   string `path:"id" format:"uuid"`
	Body struct {
		First      string `json:"first" maxLength:"15"`
		Last       string `json:"last,omitempty" maxLength:"15" doc:"The end of a range; empty adds one address."`
		Kind       string `json:"kind" enum:"dhcp,static,held"`
		MAC        string `json:"mac,omitempty" maxLength:"17" doc:"Only for a single address. A DHCP address without one has it generated from the network's prefix."`
		AssignedTo string `json:"assigned_to,omitempty" maxLength:"100"`
	}
}

type IPAMUpdateAddressRequest struct {
	ID   string `path:"id" format:"uuid"`
	Body struct {
		Kind       string `json:"kind" enum:"dhcp,static,held"`
		MAC        string `json:"mac,omitempty" maxLength:"17" doc:"Empty on a DHCP address generates one."`
		AssignedTo string `json:"assigned_to,omitempty" maxLength:"100"`
		InUse      bool   `json:"in_use,omitempty" doc:"A VM has this DHCP address."`
	}
}

type gate func(context.Context) (*apimiddleware.Principal, error)

// RegisterUserProtected mounts IP networks and DHCP. Any member reads; changing
// is admin-only and refuses impersonation, since it decides who gets a
// customer's addresses.
func RegisterUserProtected(hapi huma.API, deps *app.Deps) {
	memberships := repo.NewMembershipRepoGorm(deps.ControlDB)
	member := func(ctx context.Context) (*apimiddleware.Principal, error) {
		p, err := apimiddleware.AssertOrgRole(ctx, memberships, control.MemberRoleMember)
		if err != nil {
			return nil, apimiddleware.OrgRoleError(err)
		}
		return p, nil
	}
	admin := func(ctx context.Context) (*apimiddleware.Principal, error) {
		p, err := apimiddleware.AssertOrgRole(ctx, memberships, control.MemberRoleAdmin, apimiddleware.RefuseImpersonation())
		if err != nil {
			return nil, apimiddleware.OrgRoleError(err)
		}
		return p, nil
	}
	register(hapi, func(ctx context.Context, orgID uuid.UUID) (*gorm.DB, error) {
		tCtx, err := deps.Tenants.GetTenantContext(ctx, orgID.String())
		if err != nil {
			slog.ErrorContext(ctx, "tenant database unavailable", "error", err)
			return nil, huma.NewError(http.StatusServiceUnavailable, "this organization's storage is not ready yet")
		}
		return tCtx.DB, nil
	}, member, admin)
}

type routes struct {
	tenantDB      func(context.Context, uuid.UUID) (*gorm.DB, error)
	member, admin gate
}

func (rt routes) respond(ctx context.Context, r *repo.IPAMRepo, n *tenant.IPNetwork) (*IPAMNetworkResponse, error) {
	counts, err := r.HypervisorCounts(ctx)
	if err != nil {
		return nil, mapErr(ctx, err)
	}
	return &IPAMNetworkResponse{Body: toView(*n, counts)}, nil
}

// change runs one admin change, audits it, and answers with the network.
func (rt routes) change(ctx context.Context, action, what string,
	fn func(r *repo.IPAMRepo) (*tenant.IPNetwork, error),
) (*IPAMNetworkResponse, error) {
	p, err := rt.admin(ctx)
	if err != nil {
		return nil, err
	}
	db, err := rt.tenantDB(ctx, p.OrganizationID)
	if err != nil {
		return nil, err
	}
	r := repo.NewIPAMRepo(db)
	n, err := fn(r)
	if err != nil {
		return nil, mapErr(ctx, err)
	}
	fleet.AuditOK(ctx, db, p, action, tenant.AuditTargetIPNetwork, &n.ID,
		map[string]any{"network": n.Name, "change": what})
	return rt.respond(ctx, r, n)
}

func op(id, tag, method, path, summary, description string) huma.Operation {
	return huma.Operation{
		OperationID: id, Method: method, Path: path, Summary: summary, Description: description,
		Tags: []string{tag}, Security: apimiddleware.SecurityUserOrKey,
	}
}

func register(hapi huma.API, tenantDB func(context.Context, uuid.UUID) (*gorm.DB, error), member, admin gate) {
	rt := routes{tenantDB: tenantDB, member: member, admin: admin}
	registerIPAM(hapi, rt)
	registerDHCP(hapi, rt)
}

func registerIPAM(hapi huma.API, rt routes) {
	ipamOp := func(id, method, path, summary, description string) huma.Operation {
		return op(id, "IPAM", method, path, summary, description)
	}

	huma.Register(hapi, ipamOp("ipam-networks-list", http.MethodGet, "/ipam/networks", "List IP networks",
		"Each is one layer-2 segment, with the public blocks routed to it and what each address is used for."),
		func(ctx context.Context, _ *struct{}) (*IPAMListResponse, error) {
			p, err := rt.member(ctx)
			if err != nil {
				return nil, err
			}
			db, err := rt.tenantDB(ctx, p.OrganizationID)
			if err != nil {
				return nil, err
			}
			r := repo.NewIPAMRepo(db)
			list, err := r.List(ctx)
			if err != nil {
				return nil, mapErr(ctx, err)
			}
			counts, err := r.HypervisorCounts(ctx)
			if err != nil {
				return nil, mapErr(ctx, err)
			}
			out := &IPAMListResponse{}
			out.Body.LeaseOptions = tenant.DHCPLeaseSeconds
			out.Body.Networks = make([]IPAMNetworkView, 0, len(list))
			for _, n := range list {
				out.Body.Networks = append(out.Body.Networks, toView(n, counts))
			}
			return out, nil
		})

	create := ipamOp("ipam-networks-create", http.MethodPost, "/ipam/networks", "Create an IP network", "")
	create.DefaultStatus = http.StatusCreated
	huma.Register(hapi, create, func(ctx context.Context, in *IPAMCreateNetworkRequest) (*IPAMNetworkResponse, error) {
		return rt.change(ctx, tenant.AuditIPNetworkCreate, "network", func(r *repo.IPAMRepo) (*tenant.IPNetwork, error) {
			return r.CreateNetwork(ctx, networkModel(in.Body))
		})
	})

	huma.Register(hapi, ipamOp("ipam-networks-update", http.MethodPut, "/ipam/networks/{id}",
		"Change an IP network's settings", "All of its settings, every time. Its blocks, clusters and DHCP are left alone."),
		func(ctx context.Context, in *IPAMUpdateNetworkRequest) (*IPAMNetworkResponse, error) {
			return rt.change(ctx, tenant.AuditIPNetworkUpdate, "settings", func(r *repo.IPAMRepo) (*tenant.IPNetwork, error) {
				return r.UpdateNetwork(ctx, uuid.MustParse(in.ID), networkModel(in.Body))
			})
		})

	remove := ipamOp("ipam-networks-delete", http.MethodDelete, "/ipam/networks/{id}", "Delete an IP network",
		"Refused while a DHCP server is assigned.")
	remove.DefaultStatus = http.StatusNoContent
	huma.Register(hapi, remove, func(ctx context.Context, in *IPAMIDRequest) (*struct{}, error) {
		p, err := rt.admin(ctx)
		if err != nil {
			return nil, err
		}
		db, err := rt.tenantDB(ctx, p.OrganizationID)
		if err != nil {
			return nil, err
		}
		id := uuid.MustParse(in.ID)
		r := repo.NewIPAMRepo(db)
		n, err := r.Get(ctx, id)
		if err != nil {
			return nil, mapErr(ctx, err)
		}
		if err := r.DeleteNetwork(ctx, id); err != nil {
			return nil, mapErr(ctx, err)
		}
		fleet.AuditOK(ctx, db, p, tenant.AuditIPNetworkDelete, tenant.AuditTargetIPNetwork, &id, map[string]any{"network": n.Name})
		return nil, nil
	})

	huma.Register(hapi, ipamOp("ipam-networks-set-clusters", http.MethodPut, "/ipam/networks/{id}/clusters",
		"Set which clusters are on a network", "Clusters sharing a fabric attach to one network, and share its addresses and DHCP servers."),
		func(ctx context.Context, in *IPAMSetClustersRequest) (*IPAMNetworkResponse, error) {
			ids := make([]uuid.UUID, 0, len(in.Body.ClusterIDs))
			for _, s := range in.Body.ClusterIDs {
				id, err := uuid.Parse(s)
				if err != nil {
					return nil, huma.Error422UnprocessableEntity("invalid cluster id")
				}
				ids = append(ids, id)
			}
			return rt.change(ctx, tenant.AuditIPNetworkUpdate, "clusters", func(r *repo.IPAMRepo) (*tenant.IPNetwork, error) {
				return r.SetClusters(ctx, uuid.MustParse(in.ID), ids)
			})
		})

	addBlock := ipamOp("ipam-blocks-create", http.MethodPost, "/ipam/networks/{id}/blocks", "Add a public block to a network",
		"Recorded only. Serve it with DHCP separately.")
	addBlock.DefaultStatus = http.StatusCreated
	huma.Register(hapi, addBlock, func(ctx context.Context, in *IPAMAddBlockRequest) (*IPAMNetworkResponse, error) {
		b := blockModel(in.Body.IPAMBlockSettings)
		b.CIDR = strings.TrimSpace(in.Body.CIDR)
		return rt.change(ctx, tenant.AuditIPNetworkUpdate, "add "+b.CIDR, func(r *repo.IPAMRepo) (*tenant.IPNetwork, error) {
			return r.AddBlock(ctx, uuid.MustParse(in.ID), b)
		})
	})

	huma.Register(hapi, ipamOp("ipam-blocks-update", http.MethodPut, "/ipam/blocks/{id}", "Change a block's gateway and description",
		"The block itself cannot change: what is recorded in it belongs to the addresses it has now."),
		func(ctx context.Context, in *IPAMUpdateBlockRequest) (*IPAMNetworkResponse, error) {
			return rt.change(ctx, tenant.AuditIPNetworkUpdate, "block", func(r *repo.IPAMRepo) (*tenant.IPNetwork, error) {
				return r.UpdateBlock(ctx, uuid.MustParse(in.ID), blockModel(in.Body))
			})
		})

	huma.Register(hapi, ipamOp("ipam-blocks-delete", http.MethodDelete, "/ipam/blocks/{id}", "Remove a block from a network",
		"Refused while any DHCP address in it is marked in use."),
		func(ctx context.Context, in *IPAMIDRequest) (*IPAMNetworkResponse, error) {
			return rt.change(ctx, tenant.AuditIPNetworkUpdate, "remove block", func(r *repo.IPAMRepo) (*tenant.IPNetwork, error) {
				return r.DeleteBlock(ctx, uuid.MustParse(in.ID))
			})
		})

	addAddresses := ipamOp("ipam-addresses-create", http.MethodPost, "/ipam/blocks/{id}/addresses",
		"Record addresses", "A range records every address in it, each DHCP one with a MAC generated from the network's prefix.")
	addAddresses.DefaultStatus = http.StatusCreated
	huma.Register(hapi, addAddresses, func(ctx context.Context, in *IPAMAddAddressesRequest) (*IPAMNetworkResponse, error) {
		first, last := strings.TrimSpace(in.Body.First), strings.TrimSpace(in.Body.Last)
		if last == "" {
			last = first
		}
		ips, err := tenant.IPRange(first, last)
		if err != nil {
			return nil, mapErr(ctx, err)
		}
		mac := strings.TrimSpace(in.Body.MAC)
		if mac != "" {
			if len(ips) > 1 {
				return nil, huma.Error422UnprocessableEntity("a MAC address goes with one address, not a range")
			}
			if mac, err = tenant.NormalizeMAC(mac); err != nil {
				return nil, mapErr(ctx, err)
			}
		}
		return rt.change(ctx, tenant.AuditIPNetworkUpdate, "add "+first+" to "+last, func(r *repo.IPAMRepo) (*tenant.IPNetwork, error) {
			return r.AddAddresses(ctx, uuid.MustParse(in.ID), ips, in.Body.Kind, mac, strings.TrimSpace(in.Body.AssignedTo))
		})
	})

	huma.Register(hapi, ipamOp("ipam-addresses-update", http.MethodPut, "/ipam/addresses/{id}", "Change what an address is used for", ""),
		func(ctx context.Context, in *IPAMUpdateAddressRequest) (*IPAMNetworkResponse, error) {
			mac := strings.TrimSpace(in.Body.MAC)
			if mac != "" {
				var err error
				if mac, err = tenant.NormalizeMAC(mac); err != nil {
					return nil, mapErr(ctx, err)
				}
			}
			// Only a DHCP address is marked in use; changing one to another kind
			// drops the mark rather than being refused for it.
			inUse := in.Body.InUse && in.Body.Kind == tenant.IPKindDHCP
			return rt.change(ctx, tenant.AuditIPNetworkUpdate, "address", func(r *repo.IPAMRepo) (*tenant.IPNetwork, error) {
				return r.UpdateAddress(ctx, uuid.MustParse(in.ID), in.Body.Kind, mac, strings.TrimSpace(in.Body.AssignedTo), inUse)
			})
		})

	huma.Register(hapi, ipamOp("ipam-addresses-delete", http.MethodDelete, "/ipam/addresses/{id}", "Free an address",
		"Refused while a DHCP address is marked in use."),
		func(ctx context.Context, in *IPAMIDRequest) (*IPAMNetworkResponse, error) {
			return rt.change(ctx, tenant.AuditIPNetworkUpdate, "remove address", func(r *repo.IPAMRepo) (*tenant.IPNetwork, error) {
				return r.DeleteAddress(ctx, uuid.MustParse(in.ID))
			})
		})
}
