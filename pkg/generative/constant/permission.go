package constant

const (
	BashTool           = "Bash"
	QuestionTool       = "AskUserQuestion"
	UserDecisionPrefix = "user_"
	RejectDecision     = "reject"
)

const (
	AllowlistSource = "allowlist"
	BuiltInSource   = "built-in"
	ScratchSource   = "scratch"
)

const (
	SettingsDirectory        = ".claude"
	SettingsFile             = "settings.local.json"
	SharedSettingsFile       = "settings.json"
	ProjectScratchDirectory  = "tmp"
	SystemTemporaryDirectory = "/tmp"
	ScratchPrefixSeparator   = "-"
	NullDevice               = "/dev/null"
)

const (
	RulePrefix          = "Bash("
	RuleSuffix          = ")"
	RuleColonWildcard   = ":*"
	RuleSpaceWildcard   = " *"
	OptionTerminator    = "--"
	OptionPrefix        = "-"
	ChangeDirectory     = "cd"
	RemoveCommand       = "rm"
	MakeDirectory       = "mkdir"
	RemoveDirectory     = "rmdir"
	EnvCommand          = "env"
	EnvUnsetOption      = "-u"
	DirenvCommand       = "direnv"
	DirenvExecute       = "exec"
	CopyCommand         = "cp"
	MoveCommand         = "mv"
	TargetOption        = "-t"
	TargetOptionLong    = "--target-directory"
	GlobCharacters      = "*?["
	UnsafePathCharacter = "{~"
	HiddenSegmentPrefix = "."
)

const (
	BlockerArray                   = "(array assignment)"
	BlockerAssignment              = "(assignment before a command)"
	BlockerBackground              = "(background job)"
	BlockerConstruct               = "(unsupported construct)"
	BlockerEmpty                   = "(no command)"
	BlockerExpansion               = "(command from an expansion)"
	BlockerFunction                = "(function named %s)"
	BlockerGitAfterChangeDirectory = "(git after cd)"
	BlockerRecursion               = "(recursive function)"
	BlockerRedirect                = "(redirect outside scratch)"
	BlockerUnparsed                = "(unparsed)"
	BlockerVariable                = "(assignment to %s)"
)

const (
	FindCommand    = "find"
	GitCommand     = "git"
	TimeoutCommand = "timeout"
	XargsCommand   = "xargs"
	KubectlCommand = "kubectl"
	DirectoryFlag  = "-C"
	GitMetadata    = ".git"
	CommandBuiltin = "command"
	ReadCommand    = "read"
	PrintfCommand  = "printf"
	VariableOption = "-v"
	FieldSeparator = "IFS"
)

var (
	ReservedFunctionNames = []string{
		ChangeDirectory,
		RemoveCommand,
		MakeDirectory,
		RemoveDirectory,
		EnvCommand,
		DirenvCommand,
		CopyCommand,
		MoveCommand,
		GitCommand,
		FindCommand,
		KubectlCommand,
		ReadCommand,
		PrintfCommand,
		"eval",
		"exec",
		"source",
		".",
	}
	FindEscapes           = []string{"-exec", "-ok", "-delete"}
	FindExecutors         = []string{"-exec", "-execdir", "-ok", "-okdir"}
	FindTerminators       = []string{";", "+", `\;`}
	GlobSensitiveCommands = []string{"find", "sort", "sed", "gsed", "git"}
)

const (
	BraceOpen           = "{"
	BraceClose          = "}"
	BraceListSeparator  = ","
	BraceRangeSeparator = ".."
)

const PlainLeadingCharacters = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789_./~"

var ImplicitCommands = []string{
	"[",
	"cat",
	"diff",
	"du",
	"echo",
	"false",
	"grep",
	"head",
	"ls",
	"printf",
	"pwd",
	"sleep",
	"stat",
	"tail",
	"test",
	"true",
	"wc",
	"which",
}

var Wrappers = []string{
	"builtin",
	"command",
	"nice",
	"nohup",
	"noglob",
	"stdbuf",
	"timeout",
	"xargs",
}

const ExpandedCommandCharacters = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789 _./:=@%+,-"

var (
	KubectlLeadingFlags   = []string{"-A", "--all-namespaces"}
	KubectlLeadingOptions = []string{"-n", "--namespace", "--context"}
	GitLeadingFlags       = []string{"--no-pager"}
	XargsFlags            = []string{"-0", "-r", "-t", "-x"}
	XargsCountOptions     = []string{"-n", "-L", "-P", "-s"}
)

var WrapperValueOptions = map[string][]string{
	"nice":    {"-n"},
	"stdbuf":  {"-i", "-o", "-e"},
	"timeout": {"-s", "-k", "--signal", "--kill-after"},
}

var LocaleVariables = []string{
	"LANG",
	"LC_ALL",
	"LC_COLLATE",
	"LC_CTYPE",
	"LC_MESSAGES",
}

var ConfigurationVariables = []string{
	"CGO_ENABLED",
	"GOARCH",
	"GOOS",
	"GOWORK",
	"LOKI_ADDR",
	"SENTRY_PROJECT",
}

var DangerousVariables = []string{
	"PATH",
	"IFS",
	"BASH_ENV",
	"ENV",
	"LD_PRELOAD",
	"LD_LIBRARY_PATH",
	"DYLD_INSERT_LIBRARIES",
	"DYLD_LIBRARY_PATH",
	"PROMPT_COMMAND",
}
