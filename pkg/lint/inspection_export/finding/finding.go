package finding

type Finding struct {
	Path        string `json:"path"`
	Line        int    `json:"line"`
	Inspection  string `json:"inspection"`
	Severity    string `json:"severity"`
	Description string `json:"description"`
	Element     string `json:"element,omitempty"`
	Category    string `json:"category"`
}
