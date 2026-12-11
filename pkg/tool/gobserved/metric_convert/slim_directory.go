package metric_convert

type SlimDirectory struct {
	Targets    []*SlimTargetSummary `json:"targets"`
	Unresolved []*SlimUnresolved    `json:"unresolved,omitempty"`
}
