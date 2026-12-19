package argument

type PushDecision struct {
	Session       string   `json:"session"`
	Prompt        string   `json:"prompt"`
	DefaultAction string   `json:"default_action"`
	Options       []string `json:"options"`
	Frames        []string `json:"frames"`
}
