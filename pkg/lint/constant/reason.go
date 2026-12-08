package constant

const (
	ReasonExternal   Reason = "external"
	ReasonHeading    Reason = "heading"
	ReasonHome       Reason = "home"
	ReasonImage      Reason = "image"
	ReasonImport     Reason = "import"
	ReasonNetwork    Reason = "network"
	ReasonPattern    Reason = "pattern"
	ReasonRoute      Reason = "route"
	ReasonScheme     Reason = "scheme"
	ReasonSlash      Reason = "slash"
	ReasonSystem     Reason = "system"
	ReasonUnanchored Reason = "unanchored"
	ReasonUnknown    Reason = "unknown"
	ReasonTest       Reason = "test_name"
	ReasonMember     Reason = "member"
	ReasonBareSymbol Reason = "bare_symbol"
	ReasonPlugin     Reason = "plugin"
)

type Reason string
