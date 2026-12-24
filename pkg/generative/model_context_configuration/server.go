package model_context_configuration

type Server struct {
	Type    string            `json:"type"`
	Locator string            `json:"url"`
	Command string            `json:"command"`
	Headers map[string]string `json:"headers"`
}
