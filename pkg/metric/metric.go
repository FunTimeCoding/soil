package metric

import (
	"github.com/funtimecoding/soil/pkg/metric/traffic_observer"
	"github.com/funtimecoding/soil/pkg/service_concern/concern_report"
	"github.com/prometheus/client_golang/prometheus"
	"sync"
)

type Metric struct {
	registry    *prometheus.Registry
	upstream    *prometheus.HistogramVec
	once        sync.Once
	traffic     *traffic_observer.Observer
	trafficOnce sync.Once
	concerns    func() *concern_report.Report
}
