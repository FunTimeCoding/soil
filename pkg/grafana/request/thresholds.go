package request

type Thresholds struct {
	Mode  string  `json:"mode"`
	Steps []*Step `json:"steps"`
}
