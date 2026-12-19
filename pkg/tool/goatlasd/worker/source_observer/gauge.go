package source_observer

import "github.com/prometheus/client_golang/prometheus"

func gauge(
	d *prometheus.Desc,
	count int,
	source string,
) prometheus.Metric {
	return prometheus.MustNewConstMetric(
		d,
		prometheus.GaugeValue,
		float64(count),
		source,
	)
}
