package response

type Exception struct {
	Type  string   `json:"type"`
	Value string   `json:"value"`
	Stack []string `json:"stack,omitempty"`
}
