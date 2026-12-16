package argument

type Series struct {
	Match      string  `json:"match"`
	MaximumAge string  `json:"since"`
	Limit      float64 `json:"limit"`
	Offset     float64 `json:"offset"`
}
