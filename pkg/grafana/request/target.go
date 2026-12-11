package request

type Target struct {
	Expression string      `json:"expr"`
	Reference  string      `json:"refId"`
	Legend     string      `json:"legendFormat,omitzero"`
	Format     string      `json:"format,omitzero"`
	Instant    bool        `json:"instant,omitzero"`
	Datasource *Datasource `json:"datasource,omitzero"`
}
