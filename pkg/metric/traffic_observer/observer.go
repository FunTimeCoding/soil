package traffic_observer

import "github.com/prometheus/client_golang/prometheus"

type Observer struct {
	request *prometheus.HistogramVec
	opened  *prometheus.CounterVec
	open    *prometheus.GaugeVec
}
