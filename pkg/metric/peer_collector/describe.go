package peer_collector

import "github.com/prometheus/client_golang/prometheus"

func (c *Collector) Describe(d chan<- *prometheus.Desc) {
	d <- c.up
	d <- c.calls
	d <- c.dialed
	d <- c.detached
}
