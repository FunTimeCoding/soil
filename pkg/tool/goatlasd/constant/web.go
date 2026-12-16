package constant

const (
	PlacesPath       = "/places"
	PlacementsPath   = "/placements"
	SightingsPath    = "/sightings"
	DependenciesPath = "/dependencies"

	DashboardTitle    = "Atlas"
	PlacementsTitle   = "Placements"
	SightingsTitle    = "Sightings"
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

	PlaceWord        = "place"
	PlacesWord       = "places"
	PlacementWord    = "placement"
	PlacementsWord   = "placements"
	SightingWord     = "sighting"
	SightingsWord    = "sightings"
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
	PlaceUnknown     = "No such place in the atlas."
	NothingUnclaimed = "Every host on the network is in the inventory."
	NothingMatched   = "No placement carries that name."
	DialedHeading    = "Dialed here"
	NothingDialed    = "No daemon dials this place."
	NothingDepends   = "No daemon has reported a peer yet."
	NotCollected     = "Dependencies are not collected: the atlas has no Prometheus to read them from."
	RestingValue     = "resting"

	AllSightingsLink = "all sightings"
	UnclaimedOnly    = "unclaimed only"
	EveryHost        = "every host"
	SearchLabel      = "Name"
	SearchAction     = "Search"

	SourceHeader   = "Source"
	ScopeHeader    = "Scope"
	NameHeader     = "Name"
	SeenHeader     = "Last seen"
	AddressHeader  = "Address"
	HardwareHeader = "Hardware address"
	HostnameHeader = "Hostname"
	PlaceHeader    = "Place"
	CallerHeader   = "Caller"
	PeerHeader     = "Peer"
	HostHeader     = "Host"
	StateHeader    = "State"

	PlaceCountClass = "place-count"

	InlineStyle = `
.place-count { font-size: 1.6rem; font-weight: 600; margin: 0; }
`
)
