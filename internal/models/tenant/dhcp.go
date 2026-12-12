package tenant

import (
	"github.com/google/uuid"
	"gorm.io/datatypes"
)

// DHCP is a layer on an IPNetwork: the addresses are recorded there, and these
// say how Kea hands them out.

// A DHCPService is DHCP turned on for a network.
type DHCPService struct {
	NetworkID uuid.UUID `gorm:"type:uuid;primaryKey"`

	// Bridge is the host bridge Kea listens on. The host needs no address
	// inside the blocks it serves, and commonly has none.
	Bridge string `gorm:"type:varchar(15);not null"`

	// MACFilter ignores any client whose MAC does not start with the network's
	// prefix.
	MACFilter bool `gorm:"column:mac_filter;not null"`

	// ServerIdentifier and NextServer may be overridden per server.
	ServerIdentifier string `gorm:"type:varchar(15);not null"`
	NextServer       string `gorm:"type:varchar(15);not null"`
	BootFile         string `gorm:"type:varchar(128);not null"`
}

func (DHCPService) TableName() string { return "dhcp_services" }

const (
	DHCPRolePrimary = "primary"
	DHCPRoleStandby = "standby"
)

// A DHCPServer is a hypervisor running Kea for a network. One is a single
// server; two are a hot-standby pair.
type DHCPServer struct {
	HypervisorID uuid.UUID   `gorm:"type:uuid;primaryKey"`
	Hypervisor   *Hypervisor `gorm:"foreignKey:HypervisorID;constraint:OnDelete:CASCADE"`
	NetworkID    uuid.UUID   `gorm:"type:uuid;not null;uniqueIndex:ux_dhcp_servers_role,priority:1"`
	Role         string      `gorm:"type:varchar(8);not null;uniqueIndex:ux_dhcp_servers_role,priority:2;check:ck_dhcp_servers_role,role IN ('primary','standby')"`

	// HAAddress is where the peer reaches this server for lease sync. Usually
	// private, and empty on a single server.
	HAAddress string `gorm:"column:ha_address;type:varchar(15);not null"`

	// Overrides of the network's values; empty means use the network's.
	Bridge           string `gorm:"type:varchar(15);not null"`
	ServerIdentifier string `gorm:"type:varchar(15);not null"`
	NextServer       string `gorm:"type:varchar(15);not null"`
}

func (DHCPServer) TableName() string { return "dhcp_servers" }

// A DHCPSubnet is a block DHCP serves: Kea's subnet.
type DHCPSubnet struct {
	BlockID uuid.UUID `gorm:"type:uuid;primaryKey"`
	// KeaID is unique within the network; see IPNetwork.LastKeaID.
	KeaID int `gorm:"column:kea_id;not null"`

	DNSServers   datatypes.JSONSlice[string] `gorm:"column:dns_servers;type:jsonb;not null"`
	LeaseSeconds int                         `gorm:"not null"`

	Pools []DHCPPool `gorm:"foreignKey:BlockID;references:BlockID;constraint:OnDelete:CASCADE"`
}

func (DHCPSubnet) TableName() string { return "dhcp_subnets" }

// A DHCPPool is a range leased to any client the network answers.
type DHCPPool struct {
	ID      uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	BlockID uuid.UUID `gorm:"type:uuid;not null;index"`
	First   string    `gorm:"type:varchar(15);not null"`
	Last    string    `gorm:"type:varchar(15);not null"`
}

func (DHCPPool) TableName() string { return "dhcp_pools" }
