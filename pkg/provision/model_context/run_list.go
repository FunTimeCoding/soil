package model_context

type RunList struct {
	Pause *PauseSummary `json:"pause,omitempty"`
	Runs  []*RunSummary `json:"runs"`
}
