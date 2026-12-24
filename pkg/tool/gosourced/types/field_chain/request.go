package field_chain

type Request struct {
	PackagePath string
	Type        string
	Field       string
	Method      string
	Arguments   []string
	Imports     []string
}
