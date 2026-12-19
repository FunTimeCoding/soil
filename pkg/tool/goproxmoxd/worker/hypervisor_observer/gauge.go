package hypervisor_observer

import "github.com/prometheus/client_golang/prometheus"

func gauge(
	d *prometheus.Desc,
	value float64,
	labels ...string,
) prometheus.Metric {
	return prometheus.MustNewConstMetric(
		d,
		prometheus.GaugeValue,
		value,
		labels...,
	)
}
