package traffic_observer

import (
	"github.com/funtimecoding/soil/pkg/metric/constant"
	webConstant "github.com/funtimecoding/soil/pkg/web/constant"
	"github.com/prometheus/client_golang/prometheus"
)

func New(r *prometheus.Registry) *Observer {
	route := []string{constant.RouteLabel}
	result := &Observer{
		request: prometheus.NewHistogramVec(
			prometheus.HistogramOpts{
				Name: constant.TrafficRequestMetric,
				Help: constant.TrafficRequestHelp,
				Buckets: []float64{
					0.01,
					0.05,
					0.1,
					0.25,
					0.5,
					1,
					2.5,
					5,
					10,
					30,
					60,
				},
			},
			[]string{constant.RouteLabel, webConstant.MetricCodeLabel},
		),
		opened: prometheus.NewCounterVec(
			prometheus.CounterOpts{
				Name: constant.TrafficOpenedMetric,
				Help: constant.TrafficOpenedHelp,
			},
			route,
		),
		open: prometheus.NewGaugeVec(
			prometheus.GaugeOpts{
				Name: constant.TrafficOpenMetric,
				Help: constant.TrafficOpenHelp,
			},
			route,
		),
	}
	r.MustRegister(result.request, result.opened, result.open)

	return result
}
