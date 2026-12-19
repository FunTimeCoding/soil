package constant

import (
	consoleConstant "github.com/funtimecoding/soil/pkg/console/constant"
	"github.com/funtimecoding/soil/pkg/netbox/generated/client"
	"regexp"
)

const (
	HostEnvironment       = "NET_BOX_HOST"
	PortEnvironment       = "NET_BOX_PORT"
	InsecureEnvironment   = "NET_BOX_INSECURE"
	PublicHostEnvironment = "NET_BOX_PUBLIC_HOST"
	TokenEnvironment      = "NET_BOX_TOKEN" // #nosec G101

	HeldTwiceFormat  = "netbox holds more than one %s named %s"
	ScopedKindFormat = "%s of %s %s"

	NoName           = "no name"
	NoGroup          = "no group"
	NoTenant         = "no tenant"
	NoPrimaryAddress = "no primary address"
	NoComment        = "no comment"
	NoObjectType     = "no object type"
	NoDevice         = "no device"
	NoSerial         = "no serial"
	NoType           = "no type"

	PageLimit int32 = 1000

	ObjectLinkField     = "url"
	DeviceField         = "device"
	VirtualMachineField = "virtual_machine"
	NameField           = "name"
	SiteField           = "site"
	InterfaceSegment    = "/api/"

	DeviceAddress           = "dcim.device"
	InterfaceAddress        = "dcim.interface"
	PowerOutletAddress      = "dcim.poweroutlet"
	PowerPortAddress        = "dcim.powerport"
	VirtualInterfaceAddress = "virtualization.vminterface"
	VirtualMachineAddress   = "virtualization.virtualmachine"

	PrefixAddress = "ipam.prefix"

	ChoiceSetKind            = "choice set"
	ClusterKind              = "cluster"
	ClusterTypeKind          = "cluster type"
	ConfigurationContextKind = "configuration context"
	CustomFieldKind          = "custom field"
	DeviceKind               = "device"
	DeviceRoleKind           = "device role"
	DeviceTypeKind           = "device type"
	InterfaceKind            = "interface"
	PowerOutletKind          = "power outlet"
	PowerPortKind            = "power port"
	TagKind                  = "tag"
	LocationKind             = "location"
	ManufacturerKind         = "manufacturer"
	InternetAddressKind      = "address"
	PhysicalAddressKind      = "physical address"
	PlatformKind             = "platform"
	PrefixKind               = "prefix"
	RackKind                 = "rack"
	ServiceKind              = "service"
	SiteKind                 = "site"
	TenantKind               = "tenant"
	TunnelGroupKind          = "tunnel group"
	TunnelKind               = "tunnel"
	VirtualMachineKind       = "virtual machine"

	Interface = "/api"

	InventoryAll      = "all"
	InventoryChildren = "children"
	InventoryHosts    = "hosts"
	InventoryAddress  = "ansible_host"
	InventoryContext  = "ansible"

	MultipleSelection    = "multiselect"
	TextField            = "text"
	SelectionValue       = "value"
	DeviceObject         = "dcim.device"
	VirtualMachineObject = "virtualization.virtualmachine"
	ServiceObject        = "ipam.service"

	DomainNameOverrideField = "dns_name_override"

	TokenFormat   = "Token %v"
	LanguageValue = "en-US"

	ProtocolUnknown      = "protocol %q is neither tcp, udp nor sctp"
	AddressStatusUnknown = "address status %q is none of active, reserved, deprecated, dhcp, slaac"

	SignatureHeader = "X-Hook-Signature"

	FixtureAddress         = "192.168.0.1/24"
	FixturePhysicalAddress = "02:00:00:00:00:01"

	DeviceActiveStatus = "active"

	Eth0 = "eth0"
	Eth1 = "eth1"

	InterfaceVirtual      = "virtual"
	InterfaceFastEthernet = "100base-tx"
	Interface1000BaseT    = "1000base-t"
	Interface2500BaseT    = "2.5gbase-t"
	InterfaceLag          = "lag"

	RackActiveLabel     = "Active"
	RackDeprecatedLabel = "Deprecated"

	RackActive     = "active"
	RackDeprecated = "deprecated"
	RackUnknown    = "unknown"
	RackUnexpected = "unexpected"
)

var (
	Format = consoleConstant.ColorFormat.Copy()

	InternetAddressTargets = []string{
		DeviceAddress,
		InterfaceAddress,
		VirtualMachineAddress,
		VirtualInterfaceAddress,
		PrefixAddress,
	}

	PhysicalAddressTargets = []string{InterfaceAddress, VirtualInterfaceAddress}

	ServiceProtocols = []string{"tcp", "udp", "sctp"}

	NonSlug = regexp.MustCompile(`[^a-z0-9-]`)

	InterfaceTypes = []netbox.BulkInterfaceRequestType{
		InterfaceVirtual,
		InterfaceFastEthernet,
		Interface1000BaseT,
		Interface2500BaseT,
		InterfaceLag,
	}

	ObjectTypeAlias = map[string]string{
		DeviceAddress:            "Device",
		InterfaceAddress:         "Interface",
		PrefixAddress:            "Prefix",
		VirtualInterfaceAddress:  "Interface",
		VirtualMachineAddress:    "Virtual Machine",
		"dcim.consoleport":       "Console Port",
		"dcim.devicerole":        "Device Role",
		"dcim.devicetype":        "Device Type",
		"dcim.location":          "Location",
		"dcim.moduletype":        "Module Type",
		"dcim.powerport":         "Power Port",
		"dcim.rack":              "Rack",
		"dcim.site":              "Site",
		"ipam.ipaddress":         "IP Address",
		"ipam.iprange":           "IP Range",
		"ipam.vlan":              "VLAN",
		"tenancy.tenant":         "Tenant",
		"virtualization.cluster": "Cluster",
	}
)

const (
	PrefixQueryUnset = "a prefix query names no criterion"
	PrefixAmbiguous  = "expected 1 prefix matching %s, got %d"
)
