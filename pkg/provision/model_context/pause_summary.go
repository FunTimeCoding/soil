package model_context

type PauseSummary struct {
	Reason string `json:"reason"`
	Start  string `json:"start"`
	End    string `json:"end,omitempty"`
}
