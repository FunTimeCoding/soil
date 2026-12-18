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

	ProcessHostEnvironment = "PROCESS_HOST"

	IndexSource = "index"

	KindService = "service"

	ServiceLabelPrefix = "service."

	ApplicationLabel     = "app"
	ApplicationNameLabel = "app.kubernetes.io/name"

	SourceColumn         = "source"
	KindColumn           = "kind"
	ScopeColumn          = "scope"
	NameColumn           = "name"
	PackageColumn        = "package"
	VersionColumn        = "version"
	HostKindColumn       = "place_kind"
	HostIdentifierColumn = "place_identifier"
	HostNameColumn       = "place_name"
	SeenColumn           = "seen_at"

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

	WorkloadIndex   = "create unique index if not exists placement_attribution on placement (source, kind, scope, name, place_kind, place_identifier)"
	LeaseIndex      = "create unique index if not exists sighting_host on sighting (source, hardware_address)"
	PowerStateIndex = "create unique index if not exists presence_place on presence (place_kind, place_identifier)"
	DependencyIndex = "create unique index if not exists dependency_edge on dependency (job, peer)"

	WorkloadOrder   = "place_name, scope, name"
	LeaseOrder      = "place_name, hostname, address"
	PowerStateOrder = "place_name"
	DependencyOrder = "job, peer"

	PowerStateAsleep   = "asleep"
	PowerStateAwake    = "awake"
	PowerStateDarkWake = "dark_wake"

	PowerStateUnknownFormat = "power state not known: %s"

	MetricHostLabel  = "host"
	MetricStateLabel = "state"

	OutpostTargetFailedFormat = "outpost %s failed: %v\n"
	OutpostEveryTargetFailed  = "every outpost failed: %s"
	HostUnknownFormat         = "host not in the inventory: %s"
	SourceAwayFormat          = "%s skipped: %v\n"

	StartMessage = "start collect worker"
	StopMessage  = "stop collect worker"

	MetricSourceLabel = "source"

	IntervalUsage = "Collection interval"

	RetentionArgument = "retention"
	RetentionUsage    = "Age at which an unseen workload is swept"

	SweepCondition           = "source = ? and seen_at < ?"
	DependencySweepCondition = "seen_at < ?"
	HostDependencyCondition  = "place_kind = ? and place_name = ?"

	HostCondition      = "place_name = ?"
	HostKindCondition  = "place_kind = ?"
	NameCondition      = "name like ?"
	PackageCondition   = "package = ?"
	NamePattern        = "%%%s%%"
	SourceCondition    = "source = ?"
	UnclaimedCondition = "place_kind = ''"

	HostSelect = "place_name as name, place_kind as kind, place_identifier as identifier, count(*) as count"
	HostGroup  = "place_name, place_kind, place_identifier"
	HostOrder  = "count desc, place_name"

	FixtureDeviceNode         = "golf"
	FixtureVirtualMachineNode = "echo"
	FixtureService            = "relay"
	FixtureScope              = "relay"
	FixtureApplianceService   = "lighting"
	FixturePeerService        = "mirror"
	FixtureHostIdentifier     = 1
	FixtureHardwareAddress    = "02:aa:bb:cc:dd:07"
	FixtureAddress            = "198.51.100.7"
	FixtureHostname           = "foxtrot"

	FixtureInterval  = time.Minute
	FixtureRetention = time.Hour
)

var (
	FixtureOutpostNames    = []string{"alfa", "bravo", "charlie"}
	FixturePowerStateStart = time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	PowerStates            = []string{
		PowerStateAsleep,
		PowerStateAwake,
		PowerStateDarkWake,
	}
)
