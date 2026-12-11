package argument

type LabelNames struct {
	Matches string  `json:"matches"`
	Since   string  `json:"since"`
	Limit   float64 `json:"limit"`
	Offset  float64 `json:"offset"`
}
