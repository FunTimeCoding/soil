package concern_collector

import "github.com/prometheus/client_golang/prometheus"

func (c *Collector) Collect(m chan<- prometheus.Metric) {
	r := c.report()

	for _, kind := range c.kinds {
		if _, missed := r.Unchecked[kind]; missed {
			m <- prometheus.MustNewConstMetric(
				c.unchecked,
				prometheus.GaugeValue,
				1,
				kind,
			)

			continue
		}

		m <- prometheus.MustNewConstMetric(
			c.held,
			prometheus.GaugeValue,
			float64(r.Count(kind)),
			kind,
		)
	}
}
