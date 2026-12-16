package argument

type LabelValues struct {
	Label      string  `json:"label"`
	MaximumAge string  `json:"since"`
	Limit      float64 `json:"limit"`
	Offset     float64 `json:"offset"`
}
