package response

type IssueDetail struct {
	*Issue
	Version    string                    `json:"version"`
	Host       string                    `json:"host"`
	Message    string                    `json:"message,omitempty"`
	Tags       map[string]string         `json:"tags,omitempty"`
	Contexts   map[string]map[string]any `json:"contexts,omitempty"`
	Exceptions []*Exception              `json:"exceptions,omitempty"`
}
