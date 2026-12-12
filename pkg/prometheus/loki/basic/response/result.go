package response

type Result struct {
	Stream map[string]string `json:"stream"`
	Values [][]string        `json:"values"`
	Metric map[string]string `json:"metric"`
	Value  []any             `json:"value"`
}
