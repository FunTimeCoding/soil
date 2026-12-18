package model_context

type PauseSummary struct {
	Reason string `json:"reason"`
	Start  string `json:"since"`
	End    string `json:"until,omitempty"`
}
