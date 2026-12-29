package package_scope

func New(patterns ...string) *Scope {
	return &Scope{Patterns: patterns}
}
