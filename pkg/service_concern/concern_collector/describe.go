package concern_collector

import "github.com/prometheus/client_golang/prometheus"

func (c *Collector) Describe(d chan<- *prometheus.Desc) {
	d <- c.held
	d <- c.unchecked
}
