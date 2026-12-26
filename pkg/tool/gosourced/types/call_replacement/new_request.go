package call_replacement

func NewRequest(
	packagePath string,
	symbol string,
	alternatives []string,
	scope []string,
	imports []string,
	partial bool,
) *Request {
	return &Request{
		PackagePath:  packagePath,
		Symbol:       symbol,
		Alternatives: alternatives,
		Scope:        scope,
		Imports:      imports,
		Partial:      partial,
	}
}
