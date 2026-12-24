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
	HostKindColumn       = "host_kind"
	HostIdentifierColumn = "host_identifier"
	HostNameColumn       = "host_name"
	ObserveTimeColumn    = "observe_time"

	HardwareAddressColumn = "hardware_address"
	AddressColumn         = "address"
	HostnameColumn        = "hostname"
	ReservedColumn        = "reserved"

	StateColumn     = "state"
	StartTimeColumn = "start_time"

	JobColumn     = "job"
	PeerColumn    = "peer"
	TargetColumn  = "target"
	RestingColumn = "resting"

	WorkloadIndex   = "create unique index if not exists workload_attribution on workload (source, kind, scope, name, host_kind, host_identifier)"
	LeaseIndex      = "create unique index if not exists lease_hardware_address on lease (source, hardware_address)"
	PowerStateIndex = "create unique index if not exists power_state_host on power_state (host_kind, host_identifier)"
	DependencyIndex = "create unique index if not exists dependency_edge on dependency (job, peer)"

	WorkloadOrder   = "host_name, scope, name"
	LeaseOrder      = "host_name, hostname, address"
	PowerStateOrder = "host_name"
	DependencyOrder = "job, peer"

	PowerStateAsleep   = "asleep"
	PowerStateAwake    = "awake"
	PowerStateDarkWake = "dark_wake"

	PowerStateUnknownFormat = "power state not known: %s"

	MetricHostLabel  = "host"
	MetricStateLabel = "state"

	PowerStateMetric = "atlas_power_state"
	PowerStateHelp   = "The power state a host last announced, 1 for the state it holds"
	ScrapeWait       = 5 * time.Second

	OutpostTargetFailedFormat = "outpost %s failed: %v\n"
	OutpostEveryTargetFailed  = "every outpost failed: %s"
	HostUnknownFormat         = "host not in the inventory: %s"
	SourceAwayFormat          = "%s skipped: %v\n"

	StartMessage = "start collect worker"
	StopMessage  = "stop collect worker"

	MetricSourceLabel = "source"
	WorkloadsMetric   = "atlas_workloads"
	WorkloadsHelp     = "Workloads a source attributed in its last cycle"
	LeasesMetric      = "atlas_leases"
	LeasesHelp        = "Leases a source reported in its last cycle"

	IntervalUsage = "Collection interval"

	RetentionArgument = "retention"
	RetentionUsage    = "Age at which an unseen workload is swept"

	HostDependencyCondition = "host_kind = ? and host_name = ?"

	HostCondition      = "host_name = ?"
	HostKindCondition  = "host_kind = ?"
	NameCondition      = "name like ?"
	PackageCondition   = "package = ?"
	NamePattern        = "%%%s%%"
	SourceCondition    = "source = ?"
	UnclaimedCondition = "host_kind = ''"

	HostSelect = "host_name as name, host_kind as kind, host_identifier as identifier, count(*) as count"
	HostGroup  = "host_name, host_kind, host_identifier"
	HostOrder  = "count desc, host_name"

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

const SearchNameMissing = "a workload search needs a name"
const KubernetesNodeUnresolvedFormat = "kubernetes node %s is not in the inventory\n"
