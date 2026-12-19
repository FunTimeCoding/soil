package alert_observer

import "github.com/prometheus/client_golang/prometheus"

func (o *Observer) Describe(d chan<- *prometheus.Desc) {
	o.alerts.Describe(d)
	o.duration.Describe(d)
	d <- o.firing
	d <- o.records
	d <- o.lastPoll
}
