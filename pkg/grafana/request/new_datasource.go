package request

func NewDatasource(
	kind string,
	identifier string,
) *Datasource {
	return &Datasource{Type: kind, Identifier: identifier}
}
