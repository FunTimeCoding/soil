package battery_observer

import "github.com/prometheus/client_golang/prometheus"

func (o *Observer) Describe(d chan<- *prometheus.Desc) {
	for _, m := range o.measures {
		d <- m
	}

	d <- o.status
	d <- o.information
	d <- o.attached
	d <- o.driver
	d <- o.reachable
}
