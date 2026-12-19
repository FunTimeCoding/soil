package metric_convert

type SlimMetric struct {
	Name  string   `json:"name"`
	Type  string   `json:"type,omitempty"`
	Help  string   `json:"help,omitempty"`
	Users []string `json:"users,omitempty"`
}
