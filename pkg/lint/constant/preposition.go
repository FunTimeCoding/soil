package constant

var Preposition = map[string]bool{
	"of":      true,
	"by":      true,
	"for":     true,
	"at":      true,
	"until":   true,
	"in":      true,
	"through": true,
	"after":   true,
	"since":   true,
	"before":  true,
	"without": true,
	"between": true,
	"among":   true,
	"toward":  true,
	"inside":  true,
	"outside": true,
	"with":    true,
	"from":    true,
	"to":      true,
	"into":    true,
	"onto":    true,
	"on":      true,
}

const (
	QuestionSegment = "in"
	OptionSegment   = "with"
	ContextPackage  = "context"
	ContextType     = "Context"
	RequestType     = "Request"
)
