package issue_collector

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/gotelemetryd/constant"
	"github.com/prometheus/client_golang/prometheus"
)

func (c *Collector) Collect(m chan<- prometheus.Metric) {
	x, running := c.scope.Context()

	if !running {
		return
	}

	y, cancel := context.WithTimeout(x, constant.ScrapeWait)
	defer cancel()
	v, e := c.counts(y)

	if e != nil {
		m <- prometheus.NewInvalidMetric(c.issues, e)

		return
	}

	for _, n := range v {
		m <- prometheus.MustNewConstMetric(
			c.issues,
			prometheus.GaugeValue,
			float64(n.Count),
			n.Service,
		)
	}
}
