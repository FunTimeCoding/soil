package log_convert

type SlimEntry struct {
	Time   string            `json:"time"`
	Labels map[string]string `json:"labels"`
	Line   string            `json:"line,omitempty"`
	Fields map[string]any    `json:"fields,omitempty"`
}
