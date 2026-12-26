package metric

import (
	"github.com/funtimecoding/soil/pkg/metric/traffic_observer"
	"github.com/prometheus/client_golang/prometheus"
	"sync"
)

type Metric struct {
	registry    *prometheus.Registry
	upstream    *prometheus.HistogramVec
	once        sync.Once
	traffic     *traffic_observer.Observer
	trafficOnce sync.Once
}
