package lock_observer

import "github.com/prometheus/client_golang/prometheus"

func (o *Observer) Describe(d chan<- *prometheus.Desc) {
	d <- o.locked
	d <- o.age
	d <- o.seen
}
