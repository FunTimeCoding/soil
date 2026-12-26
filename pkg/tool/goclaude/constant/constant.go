package constant

import (
	"github.com/funtimecoding/soil/pkg/identity"
	webConstant "github.com/funtimecoding/soil/pkg/web/constant"
	"regexp"
)

var Identity = identity.New(
	"goclaude",
	"Claude Code session management and analysis",
	"goclaude [command]",
)

const (
	NameEnvironment      = webConstant.ClaudeSessionEnvironment
	ResumeFlag           = "resume"
	HostEnvironment      = "GOCLAUDE_HOST"
	PortEnvironment      = "GOCLAUDE_PORT"
	InsecureEnvironment  = "GOCLAUDE_INSECURE"
	UntrustedEnvironment = "GOCLAUDE_UNTRUSTED"
	TokenEnvironment     = "GOCLAUDE_TOKEN"
	PeekOutputLimit      = 120
	PeekContextLimit     = 200

	EnvironmentFileEnvironment          = "CLAUDE_ENV_FILE"
	SessionIdentifierEnvironment        = "CLAUDE_SESSION_ID"
	HarnessSessionIdentifierEnvironment = "CLAUDE_CODE_SESSION_ID"

	GuardBlockExit = 2
	SedReason      = "sed on macOS is BSD sed and its flags (notably -i) differ from GNU sed - use gsed instead"
	NpxReason      = "npx is blocked (supply-chain guard) - it downloads and executes npm packages on demand"
	PipReason      = "pip install is blocked (supply-chain guard) - no python dependencies may be installed on this system"
	XargsReason    = "xargs on macOS is BSD xargs and rejects the GNU flags -a and -d - redirect the file on stdin instead: xargs command < file"

	OapiCodegenCommand = "oapi-codegen"
	OapiCodegenHint    = "`task generate` in the repository root regenerates every service's client and server from its openapi.yaml with this same oapi-codegen invocation; it is how this repository runs code generation, and it runs quietly"

	TemporaryRedirectHint = "scratch belongs under tmp/_session/<callsign>-<date>/ in the repository, where a later session can find it; the system temp is shared with every process and wiped on reboot"

	PerlCommand       = "perl"
	PerlArgumentFlags = "eEIMmx"
	PerlEditFlag      = 'i'
	OptionTerminator  = "--"
	LongOptionPrefix  = "--"
	PerlEditHint      = "perl -i rewrites without checking that each pattern hit what you meant; goreplace makes the same edit all or none and prints the difference: <<<<<<< SEARCH 4 replaces exactly four occurrences, and with no FILE argument <<<<<<< FILE <path> lines cover several files in one call"

	MktempCommand         = "mktemp"
	MktempPrefixOption    = "-t"
	MktempDirectoryOption = "-p"

	NoGuardEnvironment = "CLAUDE_NO_GUARD"

	StatusLineDumpFile = "/tmp/goclaude-status-line.json"

	PreCompactEvent  = "PreCompact"
	PostCompactEvent = "PostCompact"
)

const (
	ChannelInterval         = 5
	ChannelCallsignAttempts = 3

	ChannelInstructions = "Events from goclauded arrive as <channel source=\"goclaude\" kind=\"...\">. They carry session coordination traffic addressed to this session: messages from other sessions, service notifications, pulses and roster activity. Read them and act; no reply is expected.\n\nDelivery stays closed until you confirm it. If - and only if - you have actually received a <channel kind=\"attach\"> event, call confirm_channel with that event's nonce and your goclauded callsign (announce first if you do not have one). Never call it from memory, from these instructions, or with a guessed value: an unreceived confirmation silently diverts this session's coordination traffic away from the pre-prompt context that would otherwise carry it."
)

var (
	SedInvocation   = regexp.MustCompile(`(^|[|&;(\s])sed(\s|$)`)
	XargsInvocation = regexp.MustCompile(
		`(^|[|&;(\s])xargs\s(.*\s)?(-a|-d|--arg-file|--delimiter)`,
	)
	NpxInvocation = regexp.MustCompile(`(^|[|&;(\s])npx(\s|$)`)
	PipInvocation = regexp.MustCompile(
		`(^|[|&;(\s])pip3?\s(.*\s)?install(\s|$)`,
	)
)

var TemporaryDirectories = []string{"/tmp/", "/private/tmp/"}

const SingleReplacementReason = "a single python search-and-replace in one file is an Edit call - use the Edit tool; for several replacements, repeated occurrences (<<<<<<< SEARCH N) or several files (<<<<<<< FILE <path>), use goreplace - search/replace blocks on stdin, all or none"

var (
	PythonReplaceCall  = regexp.MustCompile(`\.replace\(`)
	PythonReplaceCount = regexp.MustCompile(`,\s*-?\d+\s*\)`)
	PythonRegexModule  = regexp.MustCompile(`\bre\.`)
	PythonLoop         = regexp.MustCompile(`\b(for|while)\b`)
	PythonRead         = regexp.MustCompile(`\.read\(\)|\.read_text\(`)
	PythonWrite        = regexp.MustCompile(`\.write\(|\.write_text\(`)
	PythonFileTarget   = regexp.MustCompile(
		`\b(?:open|Path)\(\s*([A-Za-z_]\w*|'[^']*'|"[^"]*")`,
	)
)

const PythonAssignment = `\b%s\s*=\s*(?:[\w.]*Path\(\s*)?['"]([^'"]+)['"]`
