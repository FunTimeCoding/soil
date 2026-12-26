package source_observer

import "github.com/prometheus/client_golang/prometheus"

func (o *Observer) Collect(m chan<- prometheus.Metric) {
	o.mutex.Lock()
	defer o.mutex.Unlock()

	for source, count := range o.leases {
		m <- gauge(o.leaseCount, count, source)
	}

	for source, count := range o.workloads {
		m <- gauge(o.workloadCount, count, source)
	}

	for source, count := range o.endpoints {
		m <- gauge(o.endpointCount, count, source)
	}
}
