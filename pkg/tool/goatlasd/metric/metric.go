package metric

import "github.com/prometheus/client_golang/prometheus"

type Metric struct {
	workloads      *prometheus.GaugeVec
	leases         *prometheus.GaugeVec
	sweptWorkloads *prometheus.CounterVec
	sweptLeases    *prometheus.CounterVec
	failures       *prometheus.CounterVec
	seconds        *prometheus.HistogramVec
	powerState     *prometheus.GaugeVec
	announcements  *prometheus.CounterVec
	resting        *prometheus.GaugeVec
}
