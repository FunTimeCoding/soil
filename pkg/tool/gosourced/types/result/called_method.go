package result

type CalledMethod struct {
	Name       string
	Total      int
	Undeclared bool
	Callers    []*ModuleCaller
}
