package constant

import (
	"github.com/funtimecoding/soil/pkg/identity"
	"time"
)

var Identity = identity.New(
	"goatlasd",
	"Architecture documentation by attribution",
	"goatlasd",
)

const (
	SourceKubernetes = "kubernetes"
	SourceNetbox     = "netbox"
	SourceProcess    = "goprocessd"
	SourceLease      = "gopnsensed"
	SourceOutpost    = "gooutpostd"

	HostEnvironment     = "GOATLAS_HOST"
	PortEnvironment     = "GOATLAS_PORT"
	InsecureEnvironment = "GOATLAS_INSECURE"
	TokenEnvironment    = "GOATLAS_TOKEN"

	OutpostHostsEnvironment = "GOOUTPOST_HOSTS"

	PlaceEnvironment = "PROCESS_PLACE"

	GazetteerSource = "gazetteer"

	KindService = "service"

	ServiceLabelPrefix = "service."

	ApplicationLabel     = "app"
	ApplicationNameLabel = "app.kubernetes.io/name"

	SourceColumn          = "source"
	KindColumn            = "kind"
	ScopeColumn           = "scope"
	NameColumn            = "name"
	PackageColumn         = "package"
	VersionColumn         = "version"
	PlaceKindColumn       = "place_kind"
	PlaceIdentifierColumn = "place_identifier"
	PlaceNameColumn       = "place_name"
	SeenColumn            = "seen_at"

	HardwareAddressColumn = "hardware_address"
	AddressColumn         = "address"
	HostnameColumn        = "hostname"
	ReservedColumn        = "reserved"

	StateColumn      = "state"
	StateStartColumn = "since"

	JobColumn     = "job"
	PeerColumn    = "peer"
	HostColumn    = "host"
	RestingColumn = "resting"

	PlacementIndex  = "create unique index if not exists placement_attribution on placement (source, kind, scope, name, place_kind, place_identifier)"
	SightingIndex   = "create unique index if not exists sighting_host on sighting (source, hardware_address)"
	PresenceIndex   = "create unique index if not exists presence_place on presence (place_kind, place_identifier)"
	DependencyIndex = "create unique index if not exists dependency_edge on dependency (job, peer)"

	PlacementOrder  = "place_name, scope, name"
	SightingOrder   = "place_name, hostname, address"
	PresenceOrder   = "place_name"
	DependencyOrder = "job, peer"

	PresenceAsleep   = "asleep"
	PresenceAwake    = "awake"
	PresenceDarkWake = "dark_wake"

	PresenceStateFormat = "presence state not known: %s"

	MetricPlaceLabel = "place"
	MetricStateLabel = "state"

	OutpostTargetFailedFormat = "outpost %s failed: %v\n"
	OutpostEveryTargetFailed  = "every outpost failed: %s"
	PlaceUnknownFormat        = "place not in the inventory: %s"
	SourceAwayFormat          = "%s skipped: %v\n"

	StartMessage = "start collect worker"
	StopMessage  = "stop collect worker"

	MetricSourceLabel = "source"

	IntervalUsage = "Collection interval"

	RetentionArgument = "retention"
	RetentionUsage    = "Age at which an unseen placement is swept"

	SweepCondition           = "source = ? and seen_at < ?"
	DependencySweepCondition = "seen_at < ?"
	PlaceDependencyCondition = "place_kind = ? and place_name = ?"

	PlaceCondition     = "place_name = ?"
	PlaceKindCondition = "place_kind = ?"
	NameCondition      = "name like ?"
	PackageCondition   = "package = ?"
	NamePattern        = "%%%s%%"
	SourceCondition    = "source = ?"
	UnclaimedCondition = "place_kind = ''"

	PlaceSelect = "place_name as name, place_kind as kind, place_identifier as identifier, count(*) as count"
	PlaceGroup  = "place_name, place_kind, place_identifier"
	PlaceOrder  = "count desc, place_name"

	FixtureDeviceNode         = "golf"
	FixtureVirtualMachineNode = "echo"
	FixtureService            = "relay"
	FixtureScope              = "relay"
	FixtureApplianceService   = "lighting"
	FixturePeerService        = "mirror"
	FixturePlaceIdentifier    = 1
	FixtureHardwareAddress    = "02:aa:bb:cc:dd:07"
	FixtureAddress            = "198.51.100.7"
	FixtureHostname           = "foxtrot"

	FixtureInterval  = time.Minute
	FixtureRetention = time.Hour
)

var (
	FixtureOutpostNames  = []string{"alfa", "bravo", "charlie"}
	FixturePresenceStart = time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	PresenceStates       = []string{
		PresenceAsleep,
		PresenceAwake,
		PresenceDarkWake,
	}
)
