package metric_convert

type SlimTarget struct {
	Job       string        `json:"job"`
	Namespace string        `json:"namespace,omitempty"`
	Metrics   []*SlimMetric `json:"metrics"`
}
