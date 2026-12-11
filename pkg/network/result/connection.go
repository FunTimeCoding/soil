package result

type Connection struct {
	Host         string  `json:"host"`
	Port         int     `json:"port"`
	Address      string  `json:"address,omitempty"`
	State        string  `json:"state"`
	Milliseconds float64 `json:"milliseconds"`
	Failure      string  `json:"failure,omitempty"`
}
