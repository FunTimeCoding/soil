package goclaude

type StatusLineModelScoped struct {
	DisplayName string   `json:"display_name"`
	Utilization *float64 `json:"utilization"`
	ResetTime   *string  `json:"resets_at"`
}
