package constant

import "regexp"

const (
	MemberSeparator   = "."
	InterfacesKind    = "interfaces"
	BuiltinPackage    = "builtin"
	SummaryKind       = "resource_summary"
	ReceiverArgument  = -1
	CloseMethod       = "Close"
	ReachableMethod   = "Reachable"
	PeerPackage       = "github.com/funtimecoding/soil/pkg/peer"
	GuardType         = "Guard"
	SyncPackage       = "sync"
	TimePackage       = "time"
	TimeType          = "Time"
	ErrorType         = "error"
	NewSegment        = "new"
	MomentSegment     = "at"
	DisposesCondition = "disposes"
	ReleasesCondition = "releases"
	WrapsCondition    = "wraps"
	DrawsCondition    = "draws"
	RelaysCondition   = "relays"
	AnyField          = "<any>"
	DirectivePrefix   = "//go:"
	ByValueDirective  = "//goanalyze:by-value"
	DaemonPackage     = "daemon"
	ServiceDirectory  = "service"
)

const (
	FrontMatterDelimiterKey  = "front_matter_delimiter"
	FrontMatterDelimiterText = "No front matter delimiter"

	ImportBlankKey  = "import_blank"
	ImportBlankText = "Import block contains blank line"

	UnsortedImportsKey  = "unsorted_imports"
	UnsortedImportsText = "Imports are not sorted"

	SingleMultiImportKey  = "single_multi_import"
	SingleMultiImportText = "Single multi import"

	EmptyFunctionBodyKey  = "empty-function-body"
	EmptyFunctionBodyText = "Function body with only whitespace"

	ErrorVariableKey  = "error_variable"
	ErrorVariableText = "Use e instead of err for error variable"

	PackageNameKey  = "package_name"
	PackageNameText = "Blacklisted package name"

	MissingBlankBeforeControlKey  = "missing_blank_before_control"
	MissingBlankBeforeControlText = "Missing blank line before control block"

	MissingBlankBeforeExitKey  = "missing_blank_before_exit"
	MissingBlankBeforeExitText = "Missing blank line before return/break/continue"

	ExtraneousBlankLineKey  = "extraneous_blank_line"
	ExtraneousBlankLineText = "Extraneous blank line"

	MissingBlankAfterControlKey  = "missing_blank_after_control"
	MissingBlankAfterControlText = "Missing blank line after control block"

	StrayConstantKey  = "stray_constant"
	StrayConstantText = "Top-level const outside of a constant package"

	FixturePrefix              = "// golint:fixture "
	StrayConstantRule          = "stray_constant"
	FixtureKey                 = "fixture_directive"
	FixtureOutsideTestdataText = "golint:fixture directive outside testdata"
	FixtureUnknownRuleText     = "unknown golint:fixture rule"
	FixtureMisplacedText       = "golint:fixture directive must directly precede the declaration it exempts"

	StringConcatenationKey  = "string_concatenation"
	StringConcatenationText = "use join.Empty for pure joins, fmt.Sprintf when formatting"

	GoFormatKey  = "go_format"
	GoFormatText = "Not formatted as gofmt formats it"

	BlankInsideFunctionKey  = "blank_inside_function"
	BlankInsideFunctionText = "Blank line between statements inside function body"

	MissingBlankBeforeDeclarationKey  = "missing_blank_before_declaration"
	MissingBlankBeforeDeclarationText = "Missing blank line before declaration"

	ExtraneousTopLevelBlankKey  = "extraneous_top_level_blank"
	ExtraneousTopLevelBlankText = "Extraneous blank line between top-level declarations"

	MissingBlankBetweenVariableConstantKey  = "missing_blank_between_variable_constant"
	MissingBlankBetweenVariableConstantText = "Missing blank line between top-level const and var declarations"

	StrayBinaryKey  = "stray_binary"
	StrayBinaryText = "Stray binary detected"

	ConcurrentWriteKey  = "concurrent_write"
	ConcurrentWriteText = "changed since it was read - nothing written, run again"

	VariableGroupingKey  = "variable_grouping"
	VariableGroupingText = "Consecutive var declarations should use var (...) block"

	DeadPointerKey  = "dead_pointer"
	DeadPointerText = "Referenced path does not exist"

	AbsolutePointerKey  = "absolute_pointer"
	AbsolutePointerText = "Absolute path reference"
)

const (
	AssertPackageName  = "assert"
	AssertHelperPrefix = "assert"
	AssertTestingType  = "*testing.T"
	TesterSuffix       = "_tester"

	TesterFunctionMinimum = 2

	ExpectedParameterPrefix = "expect"
)

const (
	StubConstructor = "Stub"
	GormTag         = `gorm:"`
)

const (
	MaxLineLength = 80
	TabWidth      = 4
)

const (
	ConcernLine    = "line"
	ConcernFile    = "file"
	ConcernPackage = "package"
)

var (
	PackageBlocklist = []string{"api"}

	LinkTarget    = regexp.MustCompile(`]\(([^)]+)\)`)
	ErrorPattern  = regexp.MustCompile(`\berr(?:\s*(?::=|=[^=])|,)`)
	StringLiteral = regexp.MustCompile(`"(?:[^"\\]|\\.)*"`)
)

const (
	HTTPPackage        = "net/http"
	OwnedClientMessage = "build an owned client with web/stall_client and close it (see doc/ai/spec/http-client.md)"
)
