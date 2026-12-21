package ansible_event

type Unit struct {
	Identifier string `json:"id"`
	Name       string `json:"name"`
	Path       string `json:"path"`
	Span       *Span  `json:"duration"`
}
