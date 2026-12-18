package model_context

type StatusSummary struct {
	Pause   *PauseSummary `json:"pause,omitempty"`
	Head    string        `json:"head"`
	Last    *RunSummary   `json:"last,omitempty"`
	Running bool          `json:"running"`
	Queued  bool          `json:"queued"`
}
