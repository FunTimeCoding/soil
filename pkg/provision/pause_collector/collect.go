package pause_collector

import "github.com/prometheus/client_golang/prometheus"

func (c *Collector) Collect(m chan<- prometheus.Metric) {
	p := c.pauser.Paused()

	if p == nil {
		m <- prometheus.MustNewConstMetric(c.paused, prometheus.GaugeValue, 0)

		return
	}

	m <- prometheus.MustNewConstMetric(c.paused, prometheus.GaugeValue, 1)
	m <- prometheus.MustNewConstMetric(
		c.start,
		prometheus.GaugeValue,
		float64(p.CreatedAt.Unix()),
	)

	if p.End != nil {
		m <- prometheus.MustNewConstMetric(
			c.end,
			prometheus.GaugeValue,
			float64(p.End.Unix()),
		)
	}
}
