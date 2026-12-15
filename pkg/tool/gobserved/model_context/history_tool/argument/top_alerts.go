package argument

type TopAlerts struct {
	Count float64 `json:"count"`
	Start string  `json:"start"`
	End   string  `json:"end"`
}
