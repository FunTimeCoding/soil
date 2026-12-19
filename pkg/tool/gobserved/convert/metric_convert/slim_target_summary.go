package metric_convert

type SlimTargetSummary struct {
	Job       string `json:"job"`
	Namespace string `json:"namespace,omitempty"`
	Own       bool   `json:"own,omitzero"`
	Favourite bool   `json:"favourite,omitzero"`
	Metrics   int    `json:"metrics"`
	Used      int    `json:"used"`
}
