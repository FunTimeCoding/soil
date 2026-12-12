package log_convert

type SlimSample struct {
	Labels map[string]string `json:"labels"`
	Value  string            `json:"value"`
	Time   string            `json:"time"`
}
