package argument

type ReadConversation struct {
	Session string  `json:"session"`
	Block   string  `json:"block"`
	Count   float64 `json:"count"`
}
