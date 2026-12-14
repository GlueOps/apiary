package repo

import (
	"context"
	"errors"
	"strings"

	"github.com/google/uuid"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"github.com/glueops/apiary/internal/models/tenant"
)

var (
	ErrIPNotFound = errors.New("ipam: not found")
	// ErrIPConflict wraps a refusal that depends on other rows, with a message
	// for the operator.
	ErrIPConflict = errors.New("ipam: conflict")
)

// An IPConflictError is a well-formed request another row rules out.
type IPConflictError struct{ Msg string }

func (e *IPConflictError) Error() string        { return e.Msg }
func (e *IPConflictError) Is(target error) bool { return target == ErrIPConflict }

func ipConflict(msg string) error { return &IPConflictError{Msg: msg} }

// IPAMRepo reads and changes IP networks, and the DHCP on them, in one
// organization's database.
type IPAMRepo struct{ db *gorm.DB }

func NewIPAMRepo(db *gorm.DB) *IPAMRepo { return &IPAMRepo{db: db} }

func ipLoad(tx *gorm.DB) *gorm.DB {
	return tx.Preload("Clusters.Hive").
		Preload("Blocks", func(q *gorm.DB) *gorm.DB { return q.Order("cidr::inet") }).
		Preload("Blocks.Addresses", func(q *gorm.DB) *gorm.DB { return q.Order("ip::inet") }).
		Preload("Blocks.DHCP").
		Preload("Blocks.Leases", func(q *gorm.DB) *gorm.DB { return q.Order("ip::inet") }).
		Preload("Blocks.DHCP.Pools", func(q *gorm.DB) *gorm.DB { return q.Order("first::inet") }).
		Preload("DHCP").
		Preload("DHCPServers", func(q *gorm.DB) *gorm.DB { return q.Order("role") }).
		Preload("DHCPServers.Hypervisor")
}

func ipGet(tx *gorm.DB, id uuid.UUID) (*tenant.IPNetwork, error) {
	var n tenant.IPNetwork
	if err := ipLoad(tx).First(&n, "id = ?", id).Error; err != nil {
		return nil, ipErr(err)
	}
	return &n, nil
}

func (r *IPAMRepo) List(ctx context.Context) ([]tenant.IPNetwork, error) {
	var out []tenant.IPNetwork
	err := ipLoad(r.db.WithContext(ctx)).Order("name").Find(&out).Error
	return out, err
}

func (r *IPAMRepo) Get(ctx context.Context, id uuid.UUID) (*tenant.IPNetwork, error) {
	return ipGet(r.db.WithContext(ctx), id)
}

// HypervisorCounts is how many hypervisors each cluster has.
func (r *IPAMRepo) HypervisorCounts(ctx context.Context) (map[uuid.UUID]int, error) {
	var rows []struct {
		HiveID uuid.UUID
		N      int
	}
	err := r.db.WithContext(ctx).Model(&tenant.Hypervisor{}).
		Select("hive_id, count(*) AS n").Where("hive_id IS NOT NULL").Group("hive_id").Scan(&rows).Error
	out := make(map[uuid.UUID]int, len(rows))
	for _, row := range rows {
		out[row.HiveID] = row.N
	}
	return out, err
}

const ipLock = `SELECT pg_advisory_xact_lock(hashtext('apiary.ipam'))`

// change runs fn, then checks the network it leaves behind and rolls back if
// that cannot be recorded or served.
//
// Every change in an organization takes one lock. Overlap between blocks is not
// something a database constraint written by GORM can express, so two changes
// at once could each pass a check the other invalidates.
func (r *IPAMRepo) change(ctx context.Context, find func(tx *gorm.DB) (uuid.UUID, error),
	fn func(tx *gorm.DB, n *tenant.IPNetwork) error,
) (*tenant.IPNetwork, error) {
	var out *tenant.IPNetwork
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Exec(ipLock).Error; err != nil {
			return err
		}
		id, err := find(tx)
		if err != nil {
			return err
		}
		n, err := ipGet(tx, id)
		if err != nil {
			return err
		}
		if err := fn(tx, n); err != nil {
			return err
		}
		if out, err = ipGet(tx, id); err != nil {
			return err
		}
		if err := tenant.ValidateIPNetwork(out); err != nil {
			return err
		}
		var cidrs []string
		if err := tx.Model(&tenant.IPBlock{}).Pluck("cidr", &cidrs).Error; err != nil {
			return err
		}
		if a, b, overlap := tenant.IPOverlap(cidrs); overlap {
			return ipConflict(a + " and " + b + " overlap; a public block belongs to one network")
		}
		return nil
	})
	if err != nil {
		return nil, ipErr(err)
	}
	return out, nil
}

func ipByID(id uuid.UUID) func(*gorm.DB) (uuid.UUID, error) {
	return func(*gorm.DB) (uuid.UUID, error) { return id, nil }
}

func ipByBlock(id uuid.UUID) func(*gorm.DB) (uuid.UUID, error) {
	return func(tx *gorm.DB) (uuid.UUID, error) {
		var b tenant.IPBlock
		err := tx.First(&b, "id = ?", id).Error
		return b.NetworkID, err
	}
}

func ipByAddress(id uuid.UUID) func(*gorm.DB) (uuid.UUID, error) {
	return func(tx *gorm.DB) (uuid.UUID, error) {
		var a tenant.IPAddress
		if err := tx.First(&a, "id = ?", id).Error; err != nil {
			return uuid.Nil, err
		}
		return ipByBlock(a.BlockID)(tx)
	}
}

func ipFindBlock(n *tenant.IPNetwork, id uuid.UUID) *tenant.IPBlock {
	for i := range n.Blocks {
		if n.Blocks[i].ID == id {
			return &n.Blocks[i]
		}
	}
	return nil
}

// CreateNetwork adds a network with nothing in it.
func (r *IPAMRepo) CreateNetwork(ctx context.Context, n tenant.IPNetwork) (*tenant.IPNetwork, error) {
	return r.change(ctx, func(tx *gorm.DB) (uuid.UUID, error) {
		err := tx.Omit(clause.Associations).Create(&n).Error
		return n.ID, err
	}, func(*gorm.DB, *tenant.IPNetwork) error { return nil })
}

// UpdateNetwork replaces a network's own settings, leaving what is in it alone.
func (r *IPAMRepo) UpdateNetwork(ctx context.Context, id uuid.UUID, in tenant.IPNetwork) (*tenant.IPNetwork, error) {
	return r.change(ctx, ipByID(id), func(tx *gorm.DB, _ *tenant.IPNetwork) error {
		return tx.Model(&tenant.IPNetwork{}).Where("id = ?", id).Updates(map[string]any{
			"name": in.Name, "description": in.Description, "isolated": in.Isolated, "mac_prefix": in.MACPrefix,
		}).Error
	})
}

// DeleteNetwork removes a network no DHCP server is assigned to.
func (r *IPAMRepo) DeleteNetwork(ctx context.Context, id uuid.UUID) error {
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Exec(ipLock).Error; err != nil {
			return err
		}
		n, err := ipGet(tx, id)
		if err != nil {
			return err
		}
		if len(n.DHCPServers) > 0 {
			return ipConflict("this network still has DHCP servers assigned; unassign them first")
		}
		return tx.Delete(&tenant.IPNetwork{}, "id = ?", id).Error
	})
	return ipErr(err)
}

// SetClusters replaces which clusters are attached.
func (r *IPAMRepo) SetClusters(ctx context.Context, id uuid.UUID, hives []uuid.UUID) (*tenant.IPNetwork, error) {
	return r.change(ctx, ipByID(id), func(tx *gorm.DB, n *tenant.IPNetwork) error {
		if err := tx.Delete(&tenant.IPNetworkCluster{}, "network_id = ?", id).Error; err != nil {
			return err
		}
		n.Clusters = nil
		for _, h := range hives {
			n.Clusters = append(n.Clusters, tenant.IPNetworkCluster{HiveID: h, NetworkID: id})
		}
		if len(n.Clusters) > 0 {
			if err := tx.Omit(clause.Associations).Create(&n.Clusters).Error; err != nil {
				return err
			}
		}
		return dhcpCheckPlacement(tx, n)
	})
}

// AddBlock adds a public block, served by nothing.
func (r *IPAMRepo) AddBlock(ctx context.Context, networkID uuid.UUID, b tenant.IPBlock) (*tenant.IPNetwork, error) {
	return r.change(ctx, ipByID(networkID), func(tx *gorm.DB, _ *tenant.IPNetwork) error {
		b.NetworkID = networkID
		return tx.Omit(clause.Associations).Create(&b).Error
	})
}

// UpdateBlock changes a block's gateway and description. Not its CIDR: what is
// recorded in it, and any leases, belong to the addresses it has now.
func (r *IPAMRepo) UpdateBlock(ctx context.Context, id uuid.UUID, in tenant.IPBlock) (*tenant.IPNetwork, error) {
	return r.change(ctx, ipByBlock(id), func(tx *gorm.DB, _ *tenant.IPNetwork) error {
		return tx.Model(&tenant.IPBlock{}).Where("id = ?", id).Updates(map[string]any{
			"gateway": in.Gateway, "description": in.Description,
		}).Error
	})
}

// DeleteBlock removes a block none of whose DHCP addresses a VM has.
func (r *IPAMRepo) DeleteBlock(ctx context.Context, id uuid.UUID) (*tenant.IPNetwork, error) {
	return r.change(ctx, ipByBlock(id), func(tx *gorm.DB, n *tenant.IPNetwork) error {
		if b := ipFindBlock(n, id); b != nil {
			for _, a := range b.Addresses {
				if a.InUse {
					return ipConflict(a.IP + " is marked in use; free this block's DHCP addresses first")
				}
			}
		}
		return tx.Delete(&tenant.IPBlock{}, "id = ?", id).Error
	})
}

// AddAddresses records addresses of one kind. mac applies to a single address;
// a DHCP address without one has it generated from the network's prefix.
func (r *IPAMRepo) AddAddresses(ctx context.Context, blockID uuid.UUID, ips []string, kind, mac, assignedTo string) (*tenant.IPNetwork, error) {
	return r.change(ctx, ipByBlock(blockID), func(tx *gorm.DB, n *tenant.IPNetwork) error {
		rows := make([]tenant.IPAddress, 0, len(ips))
		for _, ip := range ips {
			a := tenant.IPAddress{BlockID: blockID, IP: ip, Kind: kind, MAC: mac, AssignedTo: assignedTo}
			if kind == tenant.IPKindDHCP && mac == "" {
				m, err := tenant.MACFor(n.MACPrefix, ip)
				if err != nil {
					return err
				}
				a.MAC = m
			}
			rows = append(rows, a)
		}
		return tx.Create(&rows).Error
	})
}

// UpdateAddress changes what an address is used for. Becoming a DHCP address
// without a MAC generates one.
func (r *IPAMRepo) UpdateAddress(ctx context.Context, id uuid.UUID, kind, mac, assignedTo string, inUse bool) (*tenant.IPNetwork, error) {
	return r.change(ctx, ipByAddress(id), func(tx *gorm.DB, n *tenant.IPNetwork) error {
		var a tenant.IPAddress
		if err := tx.First(&a, "id = ?", id).Error; err != nil {
			return err
		}
		if kind == tenant.IPKindDHCP && mac == "" {
			m, err := tenant.MACFor(n.MACPrefix, a.IP)
			if err != nil {
				return err
			}
			mac = m
		}
		return tx.Model(&tenant.IPAddress{}).Where("id = ?", id).Updates(map[string]any{
			"kind": kind, "mac": mac, "assigned_to": assignedTo, "in_use": inUse,
		}).Error
	})
}

func (r *IPAMRepo) DeleteAddress(ctx context.Context, id uuid.UUID) (*tenant.IPNetwork, error) {
	return r.change(ctx, ipByAddress(id), func(tx *gorm.DB, _ *tenant.IPNetwork) error {
		var a tenant.IPAddress
		if err := tx.First(&a, "id = ?", id).Error; err != nil {
			return err
		}
		if a.InUse {
			return ipConflict(a.IP + " is marked in use; mark it free first")
		}
		return tx.Delete(&a).Error
	})
}

func ipErr(err error) error {
	if err == nil {
		return nil
	}
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return ErrIPNotFound
	}
	msg := err.Error()
	for constraint, say := range map[string]string{
		"ux_ip_networks_name":         "a network with that name already exists",
		"ux_ip_blocks_cidr":           "that block is already recorded",
		"ux_ip_addresses_ip":          "one of those addresses is already recorded",
		"ip_network_clusters_pkey":    "a cluster can be attached to only one network, once",
		"dhcp_servers_pkey":           "a hypervisor can run DHCP for only one network",
		"fk_ip_network_clusters_hive": "no such cluster",
		"fk_dhcp_servers_hypervisor":  "no such hypervisor",
		"ck_ip_addresses_kind":        "an address is dhcp, static or held",
		"ck_dhcp_servers_role":        "a DHCP server is the primary or the standby",
		"ux_dhcp_servers_role":        "a network has one primary and at most one standby",
	} {
		if strings.Contains(msg, constraint) {
			return ipConflict(say)
		}
	}
	return err
}
