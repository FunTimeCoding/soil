package constant

import (
	"syscall"
	"time"
)

const RuntimePreemptionSignal = syscall.Signal(23)
const (
	Tilde = "~"

	TarFooterSize = 1024

	Linux   = "linux"
	Darwin  = "darwin"
	Windows = "windows"

	AMD64 = "amd64"
	ARM64 = "arm64"

	LinuxAMD64  = "linux-amd64"
	DarwinARM64 = "darwin-arm64"
	DarwinAMD64 = "darwin-amd64"

	OpenCommand     = "open"
	XdgOpenCommand  = "xdg-open"
	Shell           = "/bin/sh"
	ShellCommand    = "-c"
	PathEnvironment = "PATH"

	CommandPath                 = "cmd"
	BackrestPath                = "backrest"
	BoardPath                   = "board"
	ClaudePath                  = "claude"
	ConfigurationPath           = ".config"
	DiskPath                    = "disk"
	DocumentPath                = "doc"
	DownloadsPath               = "Downloads"
	FixturePath                 = "fixture"
	GrafanaPath                 = "grafana"
	HypertextPath               = "hypertext"
	TestdataPath                = "testdata"
	TestPath                    = "test"
	UnitPath                    = "unit"
	IntegrationPath             = "integration"
	VendorPath                  = "vendor"
	IdeaPath                    = ".idea"
	KubernetesConfigurationPath = ".kube/config"
	LicensePath                 = "license"
	LimitPath                   = "limit"
	MarkdownPath                = "markdown"
	MemoryPath                  = "memory"
	NetBoxSchemaPath            = "netbox_schema"
	NotationPath                = "notation"
	SaltPath                    = "salt"
	SearchPath                  = "search"
	StoragePath                 = ".local/share"
	VulnerabilityPath           = "vulnerability"
	WikiPath                    = "wiki"
	QuerySocketPath             = ".osquery/shell.em"

	Transmission = "tcp"
	AnyPort      = "0"

	UnknownHost = "unknown"

	Retry = 50 * time.Millisecond
)

const (
	Binary    = "bin"
	Library   = "lib"
	Local     = "local"
	Resources = "usr"
	Source    = "src"
	Temporary = "tmp"
)

const (
	DarwinLibrary = "Library"
	DarwinLogs    = "Logs"
)

var (
	OperatingSystems    = []string{Linux, Darwin}
	Architectures       = []string{AMD64, ARM64}
	SystemArchitectures = []string{LinuxAMD64, DarwinARM64, DarwinAMD64}
)

const (
	EndOfFile                         = "EOF"
	SecureShellConfigurationDirectory = ".ssh"
	KnownHostsFile                    = "known_hosts"
)
