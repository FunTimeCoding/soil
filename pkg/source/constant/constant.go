package constant

import (
	"regexp"
	"time"
)

const (
	GeneratedMarker = "// Code generated "
	GeneratedSuffix = " DO NOT EDIT."
)

const (
	WorkspaceEnvironment = "GOWORK"
	WorkspaceFile        = "go.work"
)

const (
	KeeperStandard = "stdlib"
	KeeperOwn      = "own"
	KeeperDeeper   = "deeper"
	KeeperPlain    = "already plain"
	KeeperFirst    = "first by path"
	KeeperVersion  = "version name"
	KeeperMock     = "every mock carries its owner"
)

const ConstantPackage = "constant"
const (
	MockPackage = "mock_client"
	MockSuffix  = "Mock"
)

var MockOwnerSkips = map[string]bool{"client": true, "unit": true}
var LayoutRoots = map[string]bool{
	"cmd":      true,
	"internal": true,
	"pkg":      true,
}

var KnownTags = map[string]bool{
	"aix":       true,
	"android":   true,
	"darwin":    true,
	"dragonfly": true,
	"freebsd":   true,
	"illumos":   true,
	"ios":       true,
	"js":        true,
	"linux":     true,
	"netbsd":    true,
	"openbsd":   true,
	"plan9":     true,
	"solaris":   true,
	"unix":      true,
	"wasip1":    true,
	"windows":   true,
	"386":       true,
	"amd64":     true,
	"arm":       true,
	"arm64":     true,
	"loong64":   true,
	"mips":      true,
	"mips64":    true,
	"mips64le":  true,
	"mipsle":    true,
	"ppc64":     true,
	"ppc64le":   true,
	"riscv64":   true,
	"s390x":     true,
	"wasm":      true,
	"cgo":       true,
	"ignore":    true,
	"race":      true,
}

const (
	IndexFormatVersion = "13"

	StorageName    = "gosourced"
	IndexDirectory = "index"

	IndexPackageKind    = "package"
	IndexImportsKind    = "imports"
	IndexFactsKind      = "facts"
	IndexExternalKind   = "external"
	IndexReferencesKind = "references"
	IndexUnitKind       = "unit"
	IndexClosureKind    = "closure"
	IndexMarksKind      = "marks"

	FingerprintPackageLine = "package"

	IndexBulkThreshold = 50

	IndexBuildDirectory = "build"
	GenerationMarker    = ".touched"
	GenerationTrash     = ".trash-"
)

var (
	GenerationPattern = regexp.MustCompile(`^(go|devel ).*-[0-9a-f]{12}$`)
	BuildPattern      = regexp.MustCompile(`^[0-9a-f]{16}$`)
)

const (
	GenerationRetention = 72 * time.Hour
	GenerationRefresh   = 24 * time.Hour
)
