package constant

import "regexp"

const (
	TopFile        = "top.sls"
	InitName       = "init"
	StateExtension = ".sls"
	StateSeparator = "."
	PrivatePrefix  = "_"
	AreaSuffix     = ".*"
)

const (
	AnyExpression          = ".*"
	AnyCharacterExpression = "."
)
const (
	PillarFailurePrefix = "pillar:"
	TreeBefore          = "before"
	TreeAfter           = "after"
)

const (
	StatusReached   = "reached"
	StatusPossible  = "possible"
	StatusUnreached = "unreached"
)

var (
	DefaultEnvironments = []string{"base", "prod"}

	FileReference = regexp.MustCompile(`salt:///?([^\s'"?]+)`)
	Expression    = regexp.MustCompile(`\{\{.*?\}\}`)
)
