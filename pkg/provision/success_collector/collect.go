package success_collector

import "github.com/prometheus/client_golang/prometheus"

func (c *Collector) Collect(m chan<- prometheus.Metric) {
	scopes := c.scopes()
	last, e := c.store.LastSuccesses(scopes)

	if e != nil {
		m <- prometheus.NewInvalidMetric(c.last, e)

		return
	}

	for _, s := range scopes {
		value := 0.0

		if t, okay := last[s]; okay {
			value = float64(t.Unix())
		}

		m <- prometheus.MustNewConstMetric(
			c.last,
			prometheus.GaugeValue,
			value,
			s,
		)
	}
}
