package field_chain

func NewRequest(
	packagePath string,
	typeName string,
	field string,
	method string,
	arguments []string,
	imports []string,
) *Request {
	return &Request{
		PackagePath: packagePath,
		Type:        typeName,
		Field:       field,
		Method:      method,
		Arguments:   arguments,
		Imports:     imports,
	}
}
