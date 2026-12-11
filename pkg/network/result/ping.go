package result

type Ping struct {
	Host         string    `json:"host"`
	Address      string    `json:"address"`
	Sent         int       `json:"sent"`
	Received     int       `json:"received"`
	Milliseconds []float64 `json:"milliseconds"`
	Failure      string    `json:"failure,omitempty"`
}
