package log_convert

type SlimMetricResult struct {
	Type    string       `json:"type"`
	Samples []SlimSample `json:"samples"`
	Total   int          `json:"total"`
}
