package backup_observer

import "github.com/prometheus/client_golang/prometheus"

func (o *Observer) Describe(d chan<- *prometheus.Desc) {
	d <- o.status
	d <- o.completion
	d <- o.size
	d <- o.repository
	d <- o.damage
}
