package pipeline_collector

import "github.com/prometheus/client_golang/prometheus"

func (c *Collector) Collect(m chan<- prometheus.Metric) {
	for _, e := range c.entries() {
		m <- prometheus.MustNewConstMetric(
			c.status,
			prometheus.GaugeValue,
			1,
			e.Instance,
			e.Project,
			e.Reference,
			e.Status,
		)
	}
}
