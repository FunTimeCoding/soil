package constant

const (
	HostsPath        = "/hosts"
	WorkloadsPath    = "/workloads"
	LeasesPath       = "/leases"
	DependenciesPath = "/dependencies"

	DashboardTitle    = "Atlas"
	WorkloadsTitle    = "Workloads"
	LeasesTitle       = "Leases"
	DependenciesTitle = "Dependencies"

	SearchParameter    = "name"
	UnclaimedParameter = "unclaimed"
	UnclaimedValue     = "1"

	DeviceSegment  = "device"
	MachineSegment = "machine"

	KindParameter = "kind"
	NameParameter = "name"

	DeviceLabel  = "device"
	MachineLabel = "virtual machine"

	HostWord         = "host"
	HostsWord        = "hosts"
	WorkloadWord     = "workload"
	WorkloadsWord    = "workloads"
	LeaseWord        = "lease"
	LeasesWord       = "leases"
	DependencyWord   = "dependency"
	DependenciesWord = "dependencies"
	RestingSummary   = "%d resting"

	UnclaimedSummary = "%d unclaimed"
	CardKindFormat   = "%s · %s"

	CarriesHeading   = "Runs here"
	NetworkHeading   = "Seen on the network"
	UnclaimedHeading = "Unclaimed"
	NothingCarried   = "No source has seen anything running here."
	NothingSeen      = "No lease carries this machine."
	HostUnknown      = "No such host in the atlas."
	NothingUnclaimed = "Every host on the network is in the inventory."
	NothingMatched   = "No workload carries that name."
	DialedHeading    = "Dialed here"
	NothingDialed    = "No daemon dials this host."
	NothingDepends   = "No daemon has reported a peer yet."
	NotCollected     = "Dependencies are not collected: the atlas has no Prometheus to read them from."
	RestingValue     = "resting"

	AllLeasesLink = "all leases"
	UnclaimedOnly = "unclaimed only"
	EveryHost     = "every host"
	SearchLabel   = "Name"
	SearchAction  = "Search"

	SourceHeader   = "Source"
	ScopeHeader    = "Scope"
	NameHeader     = "Name"
	SeenHeader     = "Last seen"
	AddressHeader  = "Address"
	HardwareHeader = "Hardware address"
	HostnameHeader = "Hostname"
	HostHeader     = "Host"
	CallerHeader   = "Caller"
	PeerHeader     = "Peer"
	TargetHeader   = "Target"
	StateHeader    = "State"

	HostCountClass = "host-count"

	InlineStyle = `
.host-count { font-size: 1.6rem; font-weight: 600; margin: 0; }
`
)
