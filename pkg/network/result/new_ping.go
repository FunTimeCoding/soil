package result

func NewPing(host string) *Ping {
	return &Ping{Host: host, Milliseconds: []float64{}}
}
