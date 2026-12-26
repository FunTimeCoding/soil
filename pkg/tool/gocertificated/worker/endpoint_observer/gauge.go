package endpoint_observer

import "github.com/prometheus/client_golang/prometheus"

func gauge(
	d *prometheus.Desc,
	value float64,
	label ...string,
) prometheus.Metric {
	return prometheus.MustNewConstMetric(
		d,
		prometheus.GaugeValue,
		value,
		label...,
	)
}
