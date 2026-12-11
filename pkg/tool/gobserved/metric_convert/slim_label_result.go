package metric_convert

type SlimLabelResult struct {
	Values   []string `json:"values"`
	Total    int      `json:"total"`
	Warnings []string `json:"warnings,omitempty"`
	Notices  []string `json:"notices,omitempty"`
}
