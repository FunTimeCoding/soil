package success_collector

import (
	"context"
	"github.com/funtimecoding/soil/pkg/provision/constant"
	"github.com/prometheus/client_golang/prometheus"
)

func (c *Collector) Collect(m chan<- prometheus.Metric) {
	x, running := c.scope.Context()

	if !running {
		return
	}

	y, cancel := context.WithTimeout(x, constant.LastSuccessWait)
	defer cancel()
	scopes := c.scopes()
	last, e := c.store.LastSuccesses(y, scopes)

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
