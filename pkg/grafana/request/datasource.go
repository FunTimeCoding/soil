package request

type Datasource struct {
	Type       string `json:"type"`
	Identifier string `json:"uid"`
	Name       string `json:"-"`
}
