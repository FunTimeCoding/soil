package constant

import "regexp"

const (
	MemberSeparator    = "."
	InterfacesKind     = "interfaces"
	BuiltinPackage     = "builtin"
	SummaryKind        = "resource_summary"
	ReceiverArgument   = -1
	CloseMethod        = "Close"
	ReachableMethod    = "Reachable"
	PeerPackage        = "github.com/funtimecoding/soil/pkg/peer"
	GuardType          = "Guard"
	SyncPackage        = "sync"
	TimePackage        = "time"
	ErrorType          = "error"
	DisposesCondition  = "disposes"
	ReleasesCondition  = "releases"
	WrapsCondition     = "wraps"
	AnyField           = "<any>"
	DirectivePrefix    = "//go:"
	ValueTypeDirective = "//goanalyze:value-type"
	DaemonPackage      = "daemon"
	ServiceDirectory   = "service"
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

	UnspacedControlStartKey  = "unspaced_control_start"
	UnspacedControlStartText = "Missing blank line before control block"

	UnspacedExitKey  = "unspaced_exit"
	UnspacedExitText = "Missing blank line before return/break/continue"

	ExtraneousBlankLineKey  = "extraneous_blank_line"
	ExtraneousBlankLineText = "Extraneous blank line"

	UnspacedControlEndKey  = "unspaced_control_end"
	UnspacedControlEndText = "Missing blank line after control block"

	StrayConstantKey  = "stray_constant"
	StrayConstantText = "Top-level const outside of a constant package"

	FixturePrefix          = "// golint:fixture "
	StrayConstantRule      = "stray_constant"
	FixtureKey             = "fixture_directive"
	FixtureDirectoryText   = "golint:fixture directive outside testdata"
	FixtureUnknownRuleText = "unknown golint:fixture rule"
	FixtureMisplacedText   = "golint:fixture directive must directly precede the declaration it exempts"

	StringConcatenationKey  = "string_concatenation"
	StringConcatenationText = "use join.Empty for pure joins, fmt.Sprintf when formatting"

	GoFormatKey  = "go_format"
	GoFormatText = "Not formatted as gofmt formats it"

	PaddedBlockKey  = "padded_block"
	PaddedBlockText = "Blank line inside a block"

	UnspacedDeclarationKey  = "unspaced_declaration"
	UnspacedDeclarationText = "Missing blank line before declaration"

	ExtraneousTopLevelBlankKey  = "extraneous_top_level_blank"
	ExtraneousTopLevelBlankText = "Extraneous blank line between top-level declarations"

	UnspacedGroupsKey  = "unspaced_groups"
	UnspacedGroupsText = "Missing blank line between top-level const and var declarations"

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
	MockPrefix         = "mock_"

	TesterFunctionMinimum = 2

	ExpectedParameterPrefix = "expect"
)

const (
	StubConstructor = "Stub"
	GormTag         = `gorm:"`
)

const (
	StructKeyword        = "struct"
	FunctionScopeComment = "function"
	ExampleConcernKey    = "test"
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
	HTTPPackage              = "net/http"
	OwnedClientMessage       = "build an owned client with web/stall_client and close it (see doc/ai/spec/http-client.md)"
	ErrorResponseMessage     = "build a REST error body with error_response.New, which carries its class and remedy (see doc/ai/spec/error-handling/rest.md)"
	ErrorResponsePackage     = "github.com/funtimecoding/soil/pkg/web/error_response"
	FormPackage              = "github.com/funtimecoding/soil/pkg/web/form"
	ViewPackage              = "github.com/funtimecoding/soil/pkg/web/view"
	WebUnitPackage           = "github.com/funtimecoding/soil/pkg/web/unit"
	FormAnswerMessage        = "answer a submit through view.AnswerForm or AnswerIdentifiedForm, which shows a fault as the error page and reports it (see doc/ai/spec/service-tool/web.md, Form Errors)"
	GormPackage              = "gorm.io/gorm"
	GormDatabase             = "DB"
	RelationalPackage        = "github.com/funtimecoding/soil/pkg/relational"
	ManualTransactionPackage = "github.com/funtimecoding/soil/pkg/relational/manual_transaction"
	TransactionMessage       = "open and end a transaction through relational.ReadSnapshot, relational.WriteSerializable or manual_transaction (see doc/ai/spec/database.md, Stores)"
)
