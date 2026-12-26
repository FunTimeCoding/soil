package source_observer

import "github.com/prometheus/client_golang/prometheus"

func (o *Observer) Describe(d chan<- *prometheus.Desc) {
	d <- o.leaseCount
	d <- o.workloadCount
	d <- o.endpointCount
}
