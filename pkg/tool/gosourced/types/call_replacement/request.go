package call_replacement

type Request struct {
	PackagePath  string
	Symbol       string
	Alternatives []string
	Scope        []string
	Imports      []string
	Partial      bool
}
