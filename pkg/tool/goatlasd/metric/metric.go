package metric

import "github.com/prometheus/client_golang/prometheus"

type Metric struct {
	sweptWorkloads *prometheus.CounterVec
	sweptLeases    *prometheus.CounterVec
	failures       *prometheus.CounterVec
	seconds        *prometheus.HistogramVec
	announcements  *prometheus.CounterVec
}
