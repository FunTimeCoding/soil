package argument

type QueryRange struct {
	Query  string  `json:"query"`
	Start  string  `json:"start"`
	End    string  `json:"end"`
	Step   float64 `json:"step"`
	Limit  float64 `json:"limit"`
	Offset float64 `json:"offset"`
}
