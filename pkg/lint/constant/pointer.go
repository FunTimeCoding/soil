package constant

import (
	soil "github.com/funtimecoding/soil/pkg/constant"
	webConstant "github.com/funtimecoding/soil/pkg/web/constant"
	"regexp"
)

const (
	ConventionWordKey  = "convention_word"
	ConventionWordText = "Bare convention directory - anchor it with base:, expand it, or write <path>/<name>/"

	BareSlashKey  = "bare_slash"
	BareSlashText = "Bare /api/ span - write route:/api/... so it checks against the openapi specification"

	UndeclaredHostKey  = "undeclared_host"
	UndeclaredHostText = "Locator host not declared in front matter hosts"

	DeadHeadingKey  = "dead_heading"
	DeadHeadingText = "Referenced heading does not exist"

	FragmentTargetKey  = "fragment_target"
	FragmentTargetText = "Fragment on a non-markdown target - only markdown headings can be referenced"

	UnregisteredMediaKey  = "unregistered_media"
	UnregisteredMediaText = "Not a registered media type - the top-level type must be one IANA registers, the subtype a restricted name (RFC 6838)"

	FragmentSeparator    = "#"
	LocatorSeparator     = "://"
	HintSeparator        = " - "
	UndeclaredSymbolHint = "the package declares no such symbol"
	NearestPrefix        = "nearest: "
	NearestFormat        = "#%s (%q)"
	NearestLimit         = 3
	MediaHintPrefix      = "if a media type, write "

	PluginRootPrefix = "${CLAUDE_PLUGIN_ROOT}/"
	PluginManifest   = ".claude-plugin/plugin.json"

	SchemeGo    = "go:"
	SchemePath  = "path:"
	SchemeRoute = "route:"
	SchemeMedia = "media:"

	BaseKey = "base"

	ConfigurationPath = "strata/tool/golint.yaml"

	PackageDirectory      = "pkg"
	RestSpecificationPath = "generated/server/openapi.yaml"
	RestRoutePrefix       = "/api/"
	RouteEllipsis         = "..."
	SubstitutionPrefix    = "s/"
	CommentPrefix         = "//"

	BraceCharacters = "{}"

	UserPathPrefix = "/Users/"
	HomePathPrefix = "/home/"
	HomePrefix     = "~"
	Quote          = "\""
)

var (
	PointerTexts = map[string]string{
		DeadPointerKey:       DeadPointerText,
		AbsolutePointerKey:   AbsolutePointerText,
		ConventionWordKey:    ConventionWordText,
		BareSlashKey:         BareSlashText,
		UndeclaredHostKey:    UndeclaredHostText,
		DeadHeadingKey:       DeadHeadingText,
		FragmentTargetKey:    FragmentTargetText,
		UnregisteredMediaKey: UnregisteredMediaText,
	}

	ImplicitHosts = []string{webConstant.Localhost, webConstant.Loopback}

	MediaTopLevelTypes = []string{
		"application",
		"audio",
		"example",
		"font",
		"haptics",
		"image",
		"message",
		"model",
		"multipart",
		"text",
		"video",
	}
	MediaSubtype = regexp.MustCompile(
		`^[A-Za-z0-9][A-Za-z0-9!#$&^_.+-]{0,126}$`,
	)

	BareNameExtensions = []string{
		soil.MarkdownExtension,
		soil.GoExtension,
		soil.MarkupExtension,
		soil.ShortMarkupExtension,
		soil.HypertextExtension,
		".py",
		".sh",
		".json",
		".toml",
		".sql",
		".txt",
		".mod",
	}

	MajorSuffix = regexp.MustCompile(`^v[0-9]+$`)
	LineSuffix  = regexp.MustCompile(`:[0-9]+$`)
	Address     = regexp.MustCompile(
		`^[0-9]+\.[0-9]+\.[0-9]+\.[0-9]+(:[0-9]*)?$`,
	)

	ConventionDirectories = []string{
		"argument",
		"base",
		"client",
		"constant",
		"convert",
		"daemon",
		"face",
		"generated",
		"helper",
		"integration",
		"mock_client",
		"mock_notifier",
		"model",
		"model_context",
		"option",
		"request",
		"response",
		"result",
		"server",
		"service",
		"store",
		"testdata",
		"tool",
		"toolset",
		"types",
		"unit",
		"util",
		"web",
		"web_interface",
		"web_service",
		"worker",
	}

	HarnessCommands = []string{
		"clear",
		"compact",
		"config",
		"help",
		"hooks",
		"mcp",
		"memory",
		"model",
		"reload-plugins",
		"resume",
		"status",
	}

	ImageRegistries = []string{
		"docker.io",
		"gcr.io",
		"ghcr.io",
		"quay.io",
		"registry.gitlab.com",
	}
)
