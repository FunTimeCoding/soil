package argument

type LabelNames struct {
	MaximumAge string  `json:"since"`
	Limit      float64 `json:"limit"`
	Offset     float64 `json:"offset"`
}
