package request

type Defaults struct {
	Unit       string      `json:"unit,omitzero"`
	Color      *Color      `json:"color,omitzero"`
	Thresholds *Thresholds `json:"thresholds,omitzero"`
}
