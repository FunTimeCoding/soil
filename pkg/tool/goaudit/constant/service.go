package constant

const (
	MissingDaemonKey            = "missing_daemon"
	MissingDaemonText           = "lifecycle daemon without daemon/ - see service-tool/daemon.md"
	MissingServiceKey           = "missing_service"
	MissingServiceText          = "daemon/ without service/ - see service-tool/daemon.md, Services"
	MixedServiceKey             = "mixed_service"
	MixedServiceText            = "service/ holds code beside the services in %s - one set of use cases or several, never both; see service-tool/README.md, Package Structure"
	RunBuildsClientKey          = "run_builds_client"
	RunBuildsClientText         = "run.go builds %s - the daemon builds it from a factory on the option"
	RunBuildsClockKey           = "run_builds_clock"
	RunBuildsClockText          = "run.go builds %s - the daemon builds its clocks and hands them out through Workers()"
	DaemonNotClosedKey          = "daemon_not_closed"
	DaemonNotClosedText         = "run.go builds the daemon but never defers its Close"
	SurfaceHoldsDaemonKey       = "surface_holds_daemon"
	SurfaceHoldsDaemonText      = "%s imports the daemon - a surface gets the services it calls; see service-tool/daemon.md, Services"
	ServiceImportsMapperKey     = "service_imports_mapper"
	ServiceImportsMapperText    = "%s imports gorm - a transaction belongs to the store's Atomically; see service-tool/daemon.md, Stores"
	UnmeasuredPeersKey          = "unmeasured_peers"
	UnmeasuredPeersText         = "run.go serves a registry but never hands the daemon's workers to its Peers - see error-handling/infrastructure.md, Peers"
	DroppedRecorderKey          = "dropped_recorder"
	DroppedRecorderText         = "the daemon's New takes a recorder but builds no %s.New with it - see service-tool/daemon.md, Surfaces"
	StrayPackageKey             = "stray_package"
	StrayPackageText            = "top-level package %s fits none of the roles - see package-taxonomy.md, Roles"
	ServerDirectory             = "server"
	GeneratedDirectory          = "generated"
	StrictConstructor           = "NewStrictHandler"
	RecordingMiddlewareFunction = "RecordingMiddleware"
	FacePackage                 = "face"
	RecorderType                = "Recorder"
	RecorderOptionMethod        = "WithRecorder"
	RawServerFunction           = "NewMCPServer"
	MetricPackage               = "metric"
	NewFunction                 = "New"
	PeersMethod                 = "Peers"
	WorkersMethod               = "Workers"
	DaemonDirectory             = "daemon"
	DaemonPackage               = "daemon"
	DaemonCloseFile             = "close.go"
	ServiceDirectory            = "service"
	ServiceType                 = "Service"
	ClockPackage                = "operation_clock"
	WorkerDirectory             = "worker"
	MapperImport                = "gorm.io/gorm"
	LifecyclePackage            = "lifecycle"
	CloseMethod                 = "Close"
	OpenPrefix                  = "Open"
)

var (
	RunPlumbing = []string{
		"daemon",
		"guard",
		"lifecycle",
		"metric",
		"option",
		"server",
		"ticker",
		"web",
	}
	Surfaces     = []string{"server", "model_context", "web"}
	PackageRoles = []string{
		"client",
		"constant",
		"convert",
		"daemon",
		"domain",
		"example",
		"external",
		"face",
		"generated",
		"integration",
		"metric",
		"migrate",
		"model",
		"model_context",
		"option",
		"server",
		"service",
		"store",
		"types",
		"unit",
		"web",
		"webhook",
		"worker",
	}
)
