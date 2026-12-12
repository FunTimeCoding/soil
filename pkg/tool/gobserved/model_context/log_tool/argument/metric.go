package argument

type Metric struct {
	Query  string  `json:"query"`
	Limit  float64 `json:"limit"`
	Offset float64 `json:"offset"`
}
