package pause_collector

import "github.com/prometheus/client_golang/prometheus"

func (c *Collector) Describe(d chan<- *prometheus.Desc) {
	d <- c.paused
	d <- c.start
	d <- c.end
}
