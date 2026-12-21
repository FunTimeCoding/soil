package constant

import (
	"github.com/funtimecoding/soil/pkg/identity"
	netboxConstant "github.com/funtimecoding/soil/pkg/netbox/constant"
	"time"
)

var Identity = identity.New(
	"gonetboxd",
	"NetBox infrastructure inventory bridge",
	"gonetboxd",
).WithInstructions(
	"NetBox infrastructure inventory - devices and virtual machines with their interfaces, addresses, local context, tags, labels and journal entries; cables, power outlets, ports and cables, ethernet power; sites, locations, platforms, roles, types, clusters, tunnels, prefixes and ranges; configuration contexts, custom fields and choice sets; the Ansible inventory NetBox describes. Reads, creates, updates and deletes.",
)

const (
	AddChoiceSetChoice             = "add_choice_set_choice"
	AddDeviceJournalEntry          = "add_device_journal_entry"
	AddDeviceTag                   = "add_device_tag"
	AddVirtualJournalEntry         = "add_virtual_journal_entry"
	AddVirtualTag                  = "add_virtual_tag"
	CreateAddress                  = "create_address"
	AnsibleInventory               = "ansible_inventory"
	CreateChoiceSet                = "create_choice_set"
	CreateCustomField              = "create_custom_field"
	DeleteChoiceSet                = "delete_choice_set"
	DeleteCustomField              = "delete_custom_field"
	ListChoiceSets                 = "list_choice_sets"
	ListCustomFields               = "list_custom_fields"
	SetDeviceCustomField           = "set_device_custom_field"
	SetVirtualCustomField          = "set_virtual_custom_field"
	UpdateChoiceSet                = "update_choice_set"
	CreateCluster                  = "create_cluster"
	CreateConfigurationContext     = "create_configuration_context"
	CreateClusterType              = "create_cluster_type"
	CreateDevice                   = "create_device"
	CreateDeviceRole               = "create_device_role"
	CreateDeviceTunnelTermination  = "create_device_tunnel_termination"
	CreateDeviceType               = "create_device_type"
	CreateInterface                = "create_interface"
	CreateManufacturer             = "create_manufacturer"
	CreatePrefix                   = "create_prefix"
	CreateSite                     = "create_site"
	CreateTag                      = "create_tag"
	CreateTenant                   = "create_tenant"
	CreateTunnel                   = "create_tunnel"
	CreateTunnelGroup              = "create_tunnel_group"
	CreateVirtualAddress           = "create_virtual_address"
	CreateVirtualInterface         = "create_virtual_interface"
	CreateVirtualMachine           = "create_virtual_machine"
	CreateVirtualTunnelTermination = "create_virtual_tunnel_termination"
	DeleteConfigurationContext     = "delete_configuration_context"
	DeleteJournalEntry             = "delete_journal_entry"
	GetConfigurationContext        = "get_configuration_context"
	GetDevice                      = "get_device"
	ListAddresses                  = "list_addresses"
	ListClusterTypes               = "list_cluster_types"
	ListClusters                   = "list_clusters"
	ListConfigurationContexts      = "list_configuration_contexts"
	ListDeviceRoles                = "list_device_roles"
	ListDeviceTypes                = "list_device_types"
	ListDevices                    = "list_devices"
	ListDeviceJournalEntries       = "list_device_journal_entries"
	ListDeviceLabels               = "list_device_labels"
	ListInterfaces                 = "list_interfaces"
	ListManufacturers              = "list_manufacturers"
	ListPrefixes                   = "list_prefixes"
	ListPrefixAddresses            = "list_prefix_addresses"
	ListSites                      = "list_sites"
	ListTags                       = "list_tags"
	ListTenants                    = "list_tenants"
	ListTunnelGroups               = "list_tunnel_groups"
	ListTunnelTerminations         = "list_tunnel_terminations"
	ListTunnels                    = "list_tunnels"
	ListVirtualJournalEntries      = "list_virtual_journal_entries"
	ListVirtualLabels              = "list_virtual_labels"
	ListVirtualMachines            = "list_virtual_machines"
	RemoveChoiceSetChoice          = "remove_choice_set_choice"
	RemoveDeviceLabel              = "remove_device_label"
	RemoveDeviceTag                = "remove_device_tag"
	RemoveVirtualLabel             = "remove_virtual_label"
	RemoveVirtualTag               = "remove_virtual_tag"
	SetDeviceLabel                 = "set_device_label"
	SetVirtualLabel                = "set_virtual_label"
	UpdateConfigurationContext     = "update_configuration_context"
	UpdateJournalEntry             = "update_journal_entry"

	UpdateDevice                       = "update_device"
	UpdateDeviceRole                   = "update_device_role"
	UpdateVirtualMachine               = "update_virtual_machine"
	GetVirtualMachine                  = "get_virtual_machine"
	ListVirtualInterfaces              = "list_virtual_interfaces"
	ListVirtualAddresses               = "list_virtual_addresses"
	ListVirtualDisks                   = "list_virtual_disks"
	CreateVirtualDisk                  = "create_virtual_disk"
	ListCables                         = "list_cables"
	CreateCable                        = "create_cable"
	DeleteCable                        = "delete_cable"
	CreatePowerOutlet                  = "create_power_outlet"
	CreatePowerPort                    = "create_power_port"
	CreatePowerCable                   = "create_power_cable"
	ListPowerOutlets                   = "list_power_outlets"
	SetInterfacePhysicalAddress        = "set_interface_physical_address"
	SetVirtualInterfacePhysicalAddress = "set_virtual_interface_physical_address"
	SetInterfaceEthernetPower          = "set_interface_ethernet_power"
	ListPhysicalAddresses              = "list_physical_addresses"
	CreateLocation                     = "create_location"
	ListLocations                      = "list_locations"
	CreatePlatform                     = "create_platform"
	ListPlatforms                      = "list_platforms"
	CreateAddressRange                 = "create_address_range"
	ListAddressRanges                  = "list_address_ranges"
	CreateWirelessNetwork              = "create_wireless_network"
	ListWirelessNetworks               = "list_wireless_networks"
	GetChoiceSet                       = "get_choice_set"
	ListDeviceTags                     = "list_device_tags"
	DeleteAddress                      = "delete_address"
	UpdateAddress                      = "update_address"
	ListServices                       = "list_services"
	CreateService                      = "create_service"
	UpdateService                      = "update_service"
	DeleteService                      = "delete_service"

	Protocol           = "protocol"
	Ports              = "ports"
	Addresses          = "addresses"
	DomainName         = "domain_name"
	DomainNameOverride = "domain_name_override"
	ObjectTypes        = "object_types"

	PrimaryAddress    = "primary_address"
	ManagementAddress = "management_address"
	Location          = "location"
	Serial            = "serial"
	CustomFields      = "custom_fields"
	LocalContext      = "local_context"
	Cores             = "cores"
	Memory            = "memory"
	Size              = "size"
	Start             = "start"
	End               = "end"
	DeviceA           = "device_a"
	InterfaceA        = "interface_a"
	DeviceB           = "device_b"
	InterfaceB        = "interface_b"
	OutletDevice      = "outlet_device"
	Outlet            = "outlet"
	PortDevice        = "port_device"
	Port              = "port"
	Mode              = "mode"

	Address         = "address"
	Cluster         = "cluster"
	ClusterType     = "cluster_type"
	Comments        = "comments"
	Description     = "description"
	Device          = "device"
	Encapsulation   = "encapsulation"
	Group           = "group"
	Interface       = "interface"
	Key             = "key"
	KeyColumn       = "key"
	Kind            = "kind"
	Manufacturer    = "manufacturer"
	Model           = "model"
	PhysicalAddress = "physical_address"
	ManagementOnly  = "management_only"
	Platform        = "platform"
	Prefix          = "prefix"
	Role            = "role"
	Site            = "site"
	Status          = "status"
	Tag             = "tag"
	Tags            = "tags"
	Tenant          = "tenant"
	Tunnel          = "tunnel"
	Type            = "type"
	Value           = "value"
	VirtualMachine  = "virtual_machine"

	VirtualMachineRole = "virtual_machine_role"

	Choice    = "choice"
	Choices   = "choices"
	ChoiceSet = "choice_set"
	Field     = "field"
	Label     = "label"
	Values    = "values"
	Payload   = "payload"
	Weight    = "weight"
	Roles     = "roles"
	Clusters  = "clusters"
	Platforms = "platforms"
	Sites     = "sites"
	Tenants   = "tenants"
)

const ConfigurationContextWeight int32 = 1000
const (
	AnsibleField = "ansible_playbook"
	SaltField    = "salt_state"
)
const (
	BookmarkTitle = "Bookmarks"
	BookmarkPath  = "/"
	BookmarkNone  = "Nothing bookmarked yet."
)

const (
	HostEnvironment     = "GONETBOX_HOST"
	TokenEnvironment    = "GONETBOX_TOKEN"
	PortEnvironment     = "GONETBOX_PORT"
	InsecureEnvironment = "GONETBOX_INSECURE"

	PowerIntentEnvironment = "GONETBOX_POWER_INTENT"
)

const (
	IntentInterval = time.Minute

	StatusMetric = "netbox_status"
	StatusHelp   = "A device or virtual machine's netbox status, 1 for the status it holds"
	KindLabel    = "kind"
	NameLabel    = "name"
	StatusLabel  = "status"
	DeviceKind   = "device"
	MachineKind  = "virtual_machine"
)

const (
	DeviceObjectType  = "device"
	MachineObjectType = "machine"
	ServiceObjectType = "service"

	FieldKindUnknown    = "custom field kind %q is neither multiselect nor text"
	FieldObjectUnknown  = "custom field object type %q is none of device, machine, service"
	ChoiceSetMissing    = "a multiselect field needs a choice set"
	ChoiceSetNotTaken   = "a text field takes no choice set"
	ParentNotOne        = "a service runs on exactly one of a device and a virtual machine"
	ServiceAddressHeld  = "%s holds no address %s"
	ServiceAddressShape = "%q is not an address"
)

var FieldObjects = map[string]string{
	DeviceObjectType:  netboxConstant.DeviceObject,
	MachineObjectType: netboxConstant.VirtualMachineObject,
	ServiceObjectType: netboxConstant.ServiceObject,
}

const ScopeNameKey = "name"
const NetBoxPeer = "netbox upstream"
const (
	StatusActive  = "active"
	StatusOffline = "offline"
)

const (
	RecordUnreachable = "netbox unreachable"
	RecordNotFound    = "not in netbox"
	RecordAmbiguous   = "netbox holds the name twice"
	RecordFailed      = "netbox update failed"
)
