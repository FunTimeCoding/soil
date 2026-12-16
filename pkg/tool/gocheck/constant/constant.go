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
)

const (
	ListFlag  = "list"
	KindFlag  = "kind"
	WordFlag  = "word"
	ScopeFlag = "scope"
)
