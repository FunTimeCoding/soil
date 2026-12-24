package document_collector

import "github.com/prometheus/client_golang/prometheus"

func (c *Collector) Collect(m chan<- prometheus.Metric) {
	for collection, count := range c.counts() {
		m <- prometheus.MustNewConstMetric(
			c.count,
			prometheus.GaugeValue,
			float64(count),
			collection,
		)
	}
}
