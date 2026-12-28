package result

func NewCallers(
	packagePath string,
	typeName string,
) *Callers {
	return &Callers{Package: packagePath, Type: typeName}
}
