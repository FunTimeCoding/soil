package constant

const (
	RootContextKey     = "root_context"
	RootContextMessage = "take the caller's context; only the call marked goanalyze:ignore root_context makes a root (see doc/ai/spec/entrypoint.md)"
)

var RootContextFunctions = []string{"Background", "TODO"}
