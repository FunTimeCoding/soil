package metric

import "github.com/prometheus/client_golang/prometheus"

type Metric struct {
	reconciled *prometheus.CounterVec
	delivered  prometheus.Histogram
	oversize   prometheus.Counter
}
