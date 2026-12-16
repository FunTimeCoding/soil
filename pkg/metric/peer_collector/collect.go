package peer_collector

import (
	"github.com/funtimecoding/soil/pkg/face"
	"github.com/prometheus/client_golang/prometheus"
)

func (c *Collector) Collect(m chan<- prometheus.Metric) {
	for _, p := range c.peers {
		up := 1.0

		if p.Unavailable() != nil {
			up = 0
		}

		m <- prometheus.MustNewConstMetric(
			c.up,
			prometheus.GaugeValue,
			up,
			p.Name(),
		)

		if a, okay := p.(face.PeerAddress); okay {
			if h := host(a.Address()); h != "" {
				m <- prometheus.MustNewConstMetric(
					c.dialed,
					prometheus.GaugeValue,
					1,
					p.Name(),
					h,
				)
			}
		}

		o, okay := p.(face.PeerOutcomes)

		if !okay {
			continue
		}

		for class, n := range o.Outcomes() {
			m <- prometheus.MustNewConstMetric(
				c.calls,
				prometheus.CounterValue,
				float64(n),
				p.Name(),
				class,
			)
		}
	}
}
