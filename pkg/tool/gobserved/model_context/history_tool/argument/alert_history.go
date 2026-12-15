package argument

type AlertHistory struct {
	Name   string  `json:"name"`
	Start  string  `json:"start"`
	End    string  `json:"end"`
	Limit  float64 `json:"limit"`
	Offset float64 `json:"offset"`
}
