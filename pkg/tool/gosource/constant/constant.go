package constant

import "github.com/funtimecoding/soil/pkg/identity"

var Identity = identity.New(
	"gosource",
	"CLI for the gosourced Go source daemon",
	"gosource [command]",
)

const (
	ModuleFlag      = "module"
	SourceFlag      = "source"
	TargetFlag      = "target"
	TextFlag        = "text"
	MethodFlag      = "method"
	PackageFlag     = "package"
	NameFlag        = "name"
	ReceiverFlag    = "receiver"
	ParameterFlag   = "parameter"
	TypeFlag        = "type"
	PositionFlag    = "position"
	ArgumentFlag    = "argument"
	AlternativeFlag = "alternative"
	ImportFlag      = "import"
	DryRunFlag      = "dry-run"
	PropagateFlag   = "propagate"
	ScopeFlag       = "scope"
)

const (
	CountsLabel   = "counts"
	UnparsedLabel = "unparsed"
	SourceSide    = "source"
	TargetSide    = "target"
	SourceArrow   = "<-"
	ModuleLabel   = "module"
	StagedLabel   = "staged"
	TextIndent    = "    "
)

const (
	NoPruneCandidates = "nothing to prune"
	RemovedFormat     = "removed %s"
)
