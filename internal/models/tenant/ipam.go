package tenant

import (
	"time"

	"github.com/google/uuid"
)

// An IPNetwork is one layer-2 segment and the public blocks routed onto it.
//
// It is the address record. Whether anything hands those addresses out is a
// layer on top: DHCP, when DHCP is non-nil. A block can be recorded here and
// never served, because the machines in it configure themselves.
//
// It is NOT part of a cluster, though usually only one attaches to it: two
// clusters can share a fabric, and then one set of addresses (and one DHCP
// server) answers both. Hanging this off Hive would let each cluster hand out
// the same address.
//
// Public blocks only. Private ranges are managed elsewhere.
//
// None of these columns carries a `default:` tag: GORM's Create drops a zero
// value on a field that has one, and false and "" are meaningful below.
type IPNetwork struct {
	ID          uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	Name        string    `gorm:"type:varchar(100);not null;uniqueIndex:ux_ip_networks_name"`
	Description string    `gorm:"type:text;not null"`

	// Isolated is an operator's statement that nobody else is on this segment.
	// Without it, DHCP pools and network boot need the MAC filter: an open pool
	// on a provider's shared segment hands our addresses to strangers.
	Isolated bool `gorm:"not null"`

	// MACPrefix is the three octets every guest MAC here starts with. Addresses
	// handed out by MAC have theirs generated from it.
	MACPrefix string `gorm:"column:mac_prefix;type:varchar(8);not null"`

	// LastKeaID is the highest DHCP subnet id ever given out here. Counted up
	// and never reused, and kept here rather than with the DHCP settings so
	// turning DHCP off and on again cannot reuse one either: Kea's lease file
	// keys leases by it, so a recycled id would attach a removed block's leases
	// to a new one.
	LastKeaID int `gorm:"not null"`

	// LeasesReportedAt is when the primary DHCP server last reported its
	// leases. Nil when none has.
	LeasesReportedAt *time.Time `gorm:"type:timestamptz"`

	Clusters []IPNetworkCluster `gorm:"foreignKey:NetworkID;constraint:OnDelete:CASCADE"`
	Blocks   []IPBlock          `gorm:"foreignKey:NetworkID;constraint:OnDelete:CASCADE"`

	DHCP        *DHCPService `gorm:"foreignKey:NetworkID;constraint:OnDelete:CASCADE"`
	DHCPServers []DHCPServer `gorm:"foreignKey:NetworkID;constraint:OnDelete:CASCADE"`

	CreatedAt time.Time `gorm:"type:timestamptz;not null;default:now()"`
	UpdatedAt time.Time `gorm:"type:timestamptz;autoUpdateTime;not null;default:now()"`
}

func (IPNetwork) TableName() string { return "ip_networks" }

// An IPNetworkCluster attaches a cluster to the network its guests are on. A
// cluster attaches to at most one: a hypervisor runs one DHCP server.
type IPNetworkCluster struct {
	HiveID    uuid.UUID `gorm:"type:uuid;primaryKey"`
	Hive      *Hive     `gorm:"foreignKey:HiveID;constraint:OnDelete:CASCADE"`
	NetworkID uuid.UUID `gorm:"type:uuid;not null;index"`
}

func (IPNetworkCluster) TableName() string { return "ip_network_clusters" }

// An IPBlock is one public block. A network holds any number, unrelated to each
// other: they are whatever the provider had.
type IPBlock struct {
	ID          uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	NetworkID   uuid.UUID `gorm:"type:uuid;not null;index"`
	CIDR        string    `gorm:"column:cidr;type:varchar(18);not null;uniqueIndex:ux_ip_blocks_cidr"`
	Gateway     string    `gorm:"type:varchar(15);not null"`
	Description string    `gorm:"type:text;not null"`

	Addresses []IPAddress `gorm:"foreignKey:BlockID;constraint:OnDelete:CASCADE"`

	// DHCP is how the block is served, or nil when it is not.
	DHCP *DHCPSubnet `gorm:"foreignKey:BlockID;constraint:OnDelete:CASCADE"`

	Leases []DHCPLease `gorm:"foreignKey:BlockID;constraint:OnDelete:CASCADE"`

	CreatedAt time.Time `gorm:"type:timestamptz;not null;default:now()"`
}

func (IPBlock) TableName() string { return "ip_blocks" }

// What an address is used for.
const (
	// IPKindDHCP: handed to one MAC by DHCP. Only in a block DHCP serves.
	IPKindDHCP = "dhcp"
	// IPKindStatic: configured on the machine itself, such as a firewall.
	IPKindStatic = "static"
	// IPKindHeld: set aside, used by nothing yet.
	IPKindHeld = "held"
)

// An IPAddress is one address spoken for. An address with no row is free.
type IPAddress struct {
	ID      uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	BlockID uuid.UUID `gorm:"type:uuid;not null;index"`
	IP      string    `gorm:"column:ip;type:varchar(15);not null;uniqueIndex:ux_ip_addresses_ip"`
	Kind    string    `gorm:"type:varchar(8);not null;check:ck_ip_addresses_kind,kind IN ('dhcp','static','held')"`

	// MAC is required for dhcp, optional for static (so an unknown MAC on the
	// wire can be traced to it), and empty for held.
	MAC string `gorm:"column:mac;type:varchar(17);not null"`

	// AssignedTo is what has it: a VM's name, "firewall", a customer.
	AssignedTo string `gorm:"type:varchar(100);not null"`

	// InUse is an operator marking a dhcp address as taken by a VM, until the
	// DHCP servers report their leases.
	InUse bool `gorm:"not null"`
}

func (IPAddress) TableName() string { return "ip_addresses" }
