package dependency_collector

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/constant"
	"github.com/prometheus/client_golang/prometheus"
)

func (c *Collector) Collect(m chan<- prometheus.Metric) {
	x, running := c.scope.Context()

	if !running {
		return
	}

	y, cancel := context.WithTimeout(x, constant.ScrapeWait)
	defer cancel()
	v, e := c.dependencies(y)

	if e != nil {
		m <- prometheus.NewInvalidMetric(c.resting, e)

		return
	}

	for _, d := range v {
		held := 0.0

		if d.Resting {
			held = 1
		}

		m <- prometheus.MustNewConstMetric(
			c.resting,
			prometheus.GaugeValue,
			held,
			d.Job,
			d.Peer,
			d.HostName,
		)
	}
}
