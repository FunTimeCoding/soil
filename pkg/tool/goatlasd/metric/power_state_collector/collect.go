package power_state_collector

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
	v, e := c.powerStates(y)

	if e != nil {
		m <- prometheus.NewInvalidMetric(c.state, e)

		return
	}

	for _, p := range v {
		for _, s := range constant.PowerStates {
			held := 0.0

			if s == p.State {
				held = 1
			}

			m <- prometheus.MustNewConstMetric(
				c.state,
				prometheus.GaugeValue,
				held,
				p.HostName,
				s,
			)
		}
	}
}
