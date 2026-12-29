package constant

import (
	"github.com/funtimecoding/soil/pkg/identity"
	"regexp"
	"time"
)

var Identity = identity.New(
	"gosourced",
	"Go source transformation daemon",
	"gosourced",
).WithInstructions(
	"Go source transformation daemon. AST-based rewriting for visibility changes, imports, package moves, and symbol renames. Multi-module - call list_modules and use_module before other operations.",
)

const (
	HostEnvironment     = "GOSOURCE_HOST"
	PortEnvironment     = "GOSOURCE_PORT"
	InsecureEnvironment = "GOSOURCE_INSECURE"
	TokenEnvironment    = "GOSOURCE_TOKEN"
)

const (
	ListModules          = "list_modules"
	UseModule            = "use_module"
	FindReferences       = "find_references"
	MatchPattern         = "match_pattern"
	FindLiterals         = "find_literals"
	IntroduceConstructor = "introduce_constructor"
	ApplyPattern         = "apply_pattern"
	ListCalls            = "list_calls"
	ChangeVisibility     = "change_visibility"
	RenameSymbol         = "rename_symbol"
	RenameSymbols        = "rename_symbols"
	RenameReceivers      = "rename_receivers"
	MoveSymbol           = "move_symbol"
	MoveSymbols          = "move_symbols"
	MoveMethods          = "move_methods"
	ExtractType          = "extract_type"
	MovePackage          = "move_package"
	RenamePackage        = "rename_package"
	RenamePackageClause  = "rename_package_clause"
	RenameModule         = "rename_module"
	SplitFile            = "split_file"
	AddImport            = "add_import"
	RemoveImport         = "remove_import"
	RetargetReferences   = "retarget_references"
	RemoveParameters     = "remove_parameters"
	AddParameters        = "add_parameters"
	NameParameters       = "name_parameters"
	ChainFieldReads      = "chain_field_reads"
	ReplaceCalls         = "replace_calls"
)

const (
	ConcernValidation          = "validation"
	ConcernRemoved             = "removed"
	ConcernAdded               = "added"
	ConcernNamed               = "named"
	ConcernChained             = "chained"
	ConcernReplaced            = "replaced"
	ConcernValueUse            = "value_use"
	ConcernStillUsed           = "still_used"
	ConcernSideEffect          = "side_effect"
	ConcernLocal               = "local"
	ConcernUnusedParameter     = "unused_parameter"
	ConcernWrittenOnly         = "written_only"
	ConcernConcurrentWrite     = "concurrent_write"
	ConcernRenamed             = "renamed"
	ConcernFamily              = "family"
	ConcernPropagated          = "propagated"
	ConcernDroppedSatisfaction = "dropped_satisfaction"
	ConcernCompile             = "compile"
	ConcernMoved               = "moved"
	ConcernExported            = "exported"
	ConcernQualified           = "qualified"
	ConcernRouted              = "routed"
	ConcernCrossPackage        = "cross-package"
	ConcernRetargeted          = "retargeted"
	ConcernReferenceLeft       = "reference_left"
	ConcernWaited              = "waited"
	ConcernRerun               = "rerun"
)

const (
	ReferenceLimit  = 25
	MemberSeparator = "."
	StandalonePath  = "standalone"
	ParameterModule = "module"
	ParameterType   = "type"
	FieldSeparator  = " "
	ModuleKind      = "module"
	RootKind        = "repository root"
	ModuleQualifier = "module"
	MissingPackage  = "missing"
	ConcernMissing  = "missing"
	ConcernChanged  = "changed"
)

const (
	SymbolFunction = "function"
	SymbolMethod   = "method"
	SymbolType     = "type"
	SymbolConstant = "constant"
	SymbolVariable = "variable"
)

const (
	IotaName         = "iota"
	BlankName        = "_"
	DotName          = "."
	TestClauseSuffix = "_test"
	VersionPrefix    = "v"
	ToolPrefix       = "go-"
	ToolSuffix       = "-go"
	IotaMarker       = " // iota "
	VariantSeparator = "@"
	OrdinalSeparator = "#"
	KeySeparator     = " "
)

const (
	ClassUnchanged    = "unchanged"
	ClassMoved        = "moved"
	ClassRenamed      = "renamed"
	ClassMovedChanged = "moved-changed"
	ClassSignature    = "signature"
	ClassBody         = "body"
	ClassAdded        = "added"
	ClassRemoved      = "removed"
)

var Classes = []string{
	ClassUnchanged,
	ClassMoved,
	ClassRenamed,
	ClassMovedChanged,
	ClassSignature,
	ClassBody,
	ClassAdded,
	ClassRemoved,
}

var QualifiedReference = regexp.MustCompile(
	`"(?:[^"\\]|\\.)*" \. [A-Za-z_][A-Za-z0-9_]*`,
)

const ReferenceSeparator = " . "
const TextContext = 2
const (
	TurnBound           = 2 * time.Minute
	CheckBound          = 5 * time.Minute
	PointerCacheContext = "pointer_cache"
	TurnReported        = time.Second
	CommitAttempts      = 3
)

var LintSources = []string{
	"pkg/lint",
	"pkg/source",
	"pkg/tool/gocheck",
	"pkg/tool/golint",
	"pkg/tool/gofix",
	"pkg/tool/goanalyze",
	"pkg/tool/goaudit",
	"pkg/tool/goreach",
}

const (
	GormPath           = "gorm.io/gorm"
	GormType           = "DB"
	TableNameMethod    = "TableName"
	AtomicallyMethod   = "Atomically"
	CallerProduction   = "production"
	CallerSupport      = "support"
	CallerTest         = "test"
	CallerInternal     = "internal"
	UsageLostCallers   = "callers"
	UsageLostTables    = "tables"
	PackageScope       = "<package scope>"
	UsageTypeParameter = "type"
)

var GormReadVerbs = []string{
	"Find",
	"First",
	"Take",
	"Last",
	"Count",
	"Pluck",
	"Scan",
	"Row",
	"Rows",
	"FirstOrCreate",
}

var GormDestinationVerbs = []string{"Scan", "Pluck"}
var GormWriteVerbs = []string{
	"Save",
	"Create",
	"CreateInBatches",
	"Update",
	"Updates",
	"UpdateColumn",
	"UpdateColumns",
	"Delete",
	"FirstOrCreate",
}

const OperationRename = "rename"
const FixtureModule = "test"
const (
	FieldRead      = "read"
	FieldWritten   = "written"
	FieldChained   = "chained"
	FieldAddressed = "addressed"
)
