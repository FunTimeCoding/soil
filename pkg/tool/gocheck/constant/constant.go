package constant

import "github.com/funtimecoding/soil/pkg/identity"

var Identity = identity.New(
	"gocheck",
	"Every lint stage in one run: golint, goaudit, gofix and goanalyze",
	"gocheck [flags] [path...]",
)

const (
	Reach       = "reach"
	Fresh       = "fresh"
	Comment     = "comment"
	OwnSession  = "own"
	LoadFailure = "load_failure"
	CleanMarks  = "gocheck"

	RewrittenSuffix   = " - on a line the fixes rewrite"
	NothingChanged    = "gocheck: nothing changed"
	StaleNotice       = "gocheck: gosourced started before %s changed - restart it, or pass --local\n"
	ReachPathConflict = "--reach and paths ask different questions - pass one"
	LoadFailureText   = "does not load: %s - %v\n"
)

const (
	UncheckedCommand   = "unchecked"
	RenameCommand      = "rename"
	ReportCommand      = "report"
	AuditCommand       = "audit"
	PrepositionCommand = "preposition"
	UnreachedCommand   = "unreached"
	InspectionCommand  = "inspection"
)

const (
	ListFlag   = "list"
	KindFlag   = "kind"
	WordFlag   = "word"
	ScopeFlag  = "scope"
	CallerFlag = "caller"
)

const (
	UnreachedWhole  = "whole   %s"
	UnreachedPartly = "partly  %s: %s"
	UnreachedKept   = "kept    %s: %s"
	UnreachedTotal  = "%d files, %d whole; %d functions unreached, %d kept"
)

const (
	InspectionTally   = "%6d open  %6d declined  %6d generated  %6d gone  %s"
	InspectionFinding = "%-9s %s:%d  %s"
	InspectionTotal   = "%d findings: %d open, %d declined, %d generated, %d gone"
)
