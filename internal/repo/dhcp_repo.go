package repo

import (
	"context"

	"github.com/google/uuid"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"github.com/glueops/apiary/internal/models/tenant"
)

// The DHCP layer of IPAMRepo: how a network's addresses are handed out.

// SetDHCP turns DHCP on for a network, or changes its settings.
func (r *IPAMRepo) SetDHCP(ctx context.Context, networkID uuid.UUID, in tenant.DHCPService) (*tenant.IPNetwork, error) {
	return r.change(ctx, ipByID(networkID), func(tx *gorm.DB, _ *tenant.IPNetwork) error {
		in.NetworkID = networkID
		return tx.Clauses(clause.OnConflict{UpdateAll: true}).Create(&in).Error
	})
}

// DisableDHCP turns DHCP off for a network that no longer uses it. The record
// of the addresses stays.
func (r *IPAMRepo) DisableDHCP(ctx context.Context, networkID uuid.UUID) (*tenant.IPNetwork, error) {
	return r.change(ctx, ipByID(networkID), func(tx *gorm.DB, n *tenant.IPNetwork) error {
		if len(n.DHCPServers) > 0 {
			return ipConflict("this network still has DHCP servers assigned; unassign them first")
		}
		for _, b := range n.Blocks {
			if b.DHCP != nil {
				return ipConflict(b.CIDR + " is still served; stop serving it first")
			}
		}
		return tx.Delete(&tenant.DHCPService{}, "network_id = ?", networkID).Error
	})
}

// SetServers replaces which hypervisors run Kea.
func (r *IPAMRepo) SetServers(ctx context.Context, networkID uuid.UUID, servers []tenant.DHCPServer) (*tenant.IPNetwork, error) {
	return r.change(ctx, ipByID(networkID), func(tx *gorm.DB, n *tenant.IPNetwork) error {
		if err := tx.Delete(&tenant.DHCPServer{}, "network_id = ?", networkID).Error; err != nil {
			return err
		}
		for i := range servers {
			servers[i].NetworkID = networkID
		}
		n.DHCPServers = servers
		if err := dhcpCheckPlacement(tx, n); err != nil {
			return err
		}
		// Before the insert, so a bad pair reads as that rather than as whichever
		// database constraint it hits first.
		if err := tenant.ValidateIPNetwork(n); err != nil {
			return err
		}
		if len(servers) == 0 {
			return nil
		}
		return tx.Omit(clause.Associations).Create(&servers).Error
	})
}

func dhcpCheckPlacement(tx *gorm.DB, n *tenant.IPNetwork) error {
	ids := make([]uuid.UUID, 0, len(n.DHCPServers))
	for _, s := range n.DHCPServers {
		ids = append(ids, s.HypervisorID)
	}
	var hvs []tenant.Hypervisor
	// A departing machine is leaving the cluster, so it does not count as in it.
	if err := tx.Where("id IN ? AND hive_id IS NOT NULL AND departing_at IS NULL", ids).
		Find(&hvs).Error; err != nil {
		return err
	}
	hiveOf := make(map[uuid.UUID]uuid.UUID, len(hvs))
	for _, h := range hvs {
		hiveOf[h.ID] = *h.HiveID
	}
	return tenant.CheckDHCPPlacement(n, hiveOf)
}

// ServeBlock serves a block with DHCP, or replaces how it is served. A block
// served for the first time gets the network's next Kea subnet id.
func (r *IPAMRepo) ServeBlock(ctx context.Context, blockID uuid.UUID, in tenant.DHCPSubnet) (*tenant.IPNetwork, error) {
	return r.change(ctx, ipByBlock(blockID), func(tx *gorm.DB, n *tenant.IPNetwork) error {
		if n.DHCP == nil {
			return ipConflict("DHCP is off on " + n.Name + "; turn it on first")
		}
		b := ipFindBlock(n, blockID)
		if b == nil {
			return ErrIPNotFound
		}
		pools := in.Pools
		in.BlockID, in.Pools = blockID, nil
		if b.DHCP == nil {
			in.KeaID = n.LastKeaID + 1
			if err := tx.Model(&tenant.IPNetwork{}).Where("id = ?", n.ID).
				Update("last_kea_id", in.KeaID).Error; err != nil {
				return err
			}
			if err := tx.Omit(clause.Associations).Create(&in).Error; err != nil {
				return err
			}
		} else if err := tx.Model(&tenant.DHCPSubnet{}).Where("block_id = ?", blockID).Updates(map[string]any{
			"dns_servers": in.DNSServers, "lease_seconds": in.LeaseSeconds,
		}).Error; err != nil {
			return err
		}
		if err := tx.Delete(&tenant.DHCPPool{}, "block_id = ?", blockID).Error; err != nil {
			return err
		}
		if len(pools) == 0 {
			return nil
		}
		for i := range pools {
			pools[i].BlockID = blockID
		}
		return tx.Create(&pools).Error
	})
}

// StopServingBlock takes a block out of DHCP once nothing in it depends on DHCP.
// Its Kea subnet id is not given back.
func (r *IPAMRepo) StopServingBlock(ctx context.Context, blockID uuid.UUID) (*tenant.IPNetwork, error) {
	return r.change(ctx, ipByBlock(blockID), func(tx *gorm.DB, n *tenant.IPNetwork) error {
		if b := ipFindBlock(n, blockID); b != nil {
			for _, a := range b.Addresses {
				if a.Kind == tenant.IPKindDHCP {
					return ipConflict(a.IP + " is handed out by DHCP; make this block's DHCP addresses static or remove them first")
				}
			}
		}
		return tx.Delete(&tenant.DHCPSubnet{}, "block_id = ?", blockID).Error
	})
}

// DHCPServes reports the network a hypervisor runs Kea for, or "".
func DHCPServes(ctx context.Context, db *gorm.DB, hypervisorID uuid.UUID) (string, error) {
	var names []string
	err := db.WithContext(ctx).Model(&tenant.DHCPServer{}).
		Joins("JOIN ip_networks n ON n.id = dhcp_servers.network_id").
		Where("dhcp_servers.hypervisor_id = ?", hypervisorID).Pluck("n.name", &names).Error
	if err != nil || len(names) == 0 {
		return "", err
	}
	return names[0], nil
}
