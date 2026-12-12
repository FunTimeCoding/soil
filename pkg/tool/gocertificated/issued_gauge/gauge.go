package issued_gauge

import (
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/store/record"
	"github.com/funtimecoding/soil/pkg/worker"
	"github.com/prometheus/client_golang/prometheus"
)

type Gauge struct {
	live   func() ([]record.Record, error)
	expiry *prometheus.GaugeVec
	clock  *worker.Worker
}
