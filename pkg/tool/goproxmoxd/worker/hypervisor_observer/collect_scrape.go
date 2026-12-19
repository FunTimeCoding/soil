package hypervisor_observer

import "github.com/prometheus/client_golang/prometheus"

func (o *Observer) collectScrape(
	m chan<- prometheus.Metric,
	hypervisor string,
	success bool,
	seconds float64,
) {
	value := 0.0

	if success {
		value = 1
	}

	m <- gauge(o.scrape.Success, value, hypervisor)
	m <- gauge(o.scrape.Duration, seconds, hypervisor)
}
