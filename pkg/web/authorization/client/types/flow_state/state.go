package flow_state

type State struct {
	Verifier        string `json:"verifier"`
	State           string `json:"state"`
	Nonce           string `json:"nonce"`
	ReturnPath      string `json:"return_path"`
	CallbackLocator string `json:"callback_locator"`
	MaximumAge      int    `json:"maximum_age,omitzero"`
}
