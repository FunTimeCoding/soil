package request

type Target struct {
	Expression string `json:"expr"`
	Reference  string `json:"refId"`
	Format     string `json:"format,omitzero"`
	Instant    bool   `json:"instant,omitzero"`
}
