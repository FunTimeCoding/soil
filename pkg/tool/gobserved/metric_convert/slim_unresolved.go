package metric_convert

type SlimUnresolved struct {
	Instance  string `json:"instance"`
	Dashboard string `json:"dashboard,omitempty"`
	Panel     string `json:"panel,omitempty"`
	Reason    string `json:"reason"`
}
