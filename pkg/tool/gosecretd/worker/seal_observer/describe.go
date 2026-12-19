package seal_observer

import "github.com/prometheus/client_golang/prometheus"

func (o *Observer) Describe(c chan<- *prometheus.Desc) {
	c <- o.sealed
	c <- o.reachable
}
