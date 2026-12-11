package result

type Resolution struct {
	Name         string   `json:"name"`
	Kind         string   `json:"kind"`
	Server       string   `json:"server"`
	Records      []string `json:"records"`
	Failure      string   `json:"failure,omitempty"`
	Milliseconds float64  `json:"milliseconds"`
}
