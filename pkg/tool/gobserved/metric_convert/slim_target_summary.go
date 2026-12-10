package metric_convert

type SlimTargetSummary struct {
	Job       string `json:"job"`
	Namespace string `json:"namespace,omitempty"`
	Metrics   int    `json:"metrics"`
	Used      int    `json:"used"`
}
