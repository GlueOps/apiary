package tenant

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/datatypes"
)

// DHCP is a layer on an IPNetwork: the addresses are recorded there, and these
// say how Kea hands them out.

// A DHCPService is DHCP turned on for a network.
type DHCPService struct {
	NetworkID uuid.UUID `gorm:"type:uuid;primaryKey"`

	// Bridge is the host bridge Kea listens on. The host needs no address
	// inside the blocks it serves, but it needs SOME IPv4 address on the
	// bridge: without one Kea 2.6 starts, reports itself running, and opens no
	// socket. The agent refuses such a bridge (bridge_unusable).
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

	// What the server's agent last reported. Observed, never set by an
	// operator. The defaults equal the zero values, so GORM dropping a zero
	// on create changes nothing (see gorm-default-tag-swallows-false).
	AppliedDigest string     `gorm:"type:varchar(71);not null;default:''"`
	Status        string     `gorm:"type:varchar(32);not null;default:''"`
	StatusDetail  string     `gorm:"type:varchar(500);not null;default:''"`
	StatusAt      *time.Time `gorm:"type:timestamptz"`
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

// What an agent says about the Kea it runs. Empty means it has said nothing.
const (
	DHCPStatusOK = "ok"
	// Assigned as standby, which needs HA. Kea is not started.
	DHCPStatusStandbyUnsupported = "standby_unsupported"
	DHCPStatusInstallFailed      = "install_failed"
	DHCPStatusKeaTooOld          = "kea_too_old"
	// The bridge is missing, or has no IPv4 address for Kea to bind.
	DHCPStatusBridge = "bridge_unusable"
	// kea-dhcp4 -t refused what was rendered.
	DHCPStatusInvalidConfig = "invalid_config"
	DHCPStatusApplyFailed   = "apply_failed"
	// The host runs a Kea config apiary did not write, and it is left alone.
	DHCPStatusForeignConfig = "foreign_config"
)

// DHCPStatuses is every status an agent may report.
var DHCPStatuses = []string{
	DHCPStatusOK, DHCPStatusStandbyUnsupported, DHCPStatusInstallFailed, DHCPStatusKeaTooOld,
	DHCPStatusBridge, DHCPStatusInvalidConfig, DHCPStatusApplyFailed, DHCPStatusForeignConfig,
}

const (
	DHCPLeaseAssigned = "assigned"
	DHCPLeaseDeclined = "declined"
)

// A DHCPLease is what a DHCP server reports it has handed out. An observation,
// kept apart from IPAddress, which records what an operator decided. The whole
// set for a network is replaced by each report from its primary.
type DHCPLease struct {
	IP        string    `gorm:"column:ip;type:varchar(15);primaryKey"`
	NetworkID uuid.UUID `gorm:"type:uuid;not null;index"`
	BlockID   uuid.UUID `gorm:"type:uuid;not null;index"`

	MAC string `gorm:"column:mac;type:varchar(17);not null"`
	// ClientID is option 61 as hex. DUID is the DUID inside it, when the client
	// sent an RFC 4361 identifier, as most Linux clients do.
	ClientID string `gorm:"column:client_id;type:varchar(510);not null"`
	DUID     string `gorm:"column:duid;type:varchar(260);not null"`
	// Hostname is whatever the client said (option 12): untrusted, sanitised.
	Hostname  string     `gorm:"type:varchar(253);not null"`
	State     string     `gorm:"type:varchar(16);not null;check:ck_dhcp_leases_state,state IN ('assigned','declined')"`
	ExpiresAt *time.Time `gorm:"type:timestamptz"`
}

func (DHCPLease) TableName() string { return "dhcp_leases" }
