package concern_collector

import (
	"github.com/funtimecoding/soil/pkg/service_concern/concern_report"
	"github.com/prometheus/client_golang/prometheus"
)

type Collector struct {
	report    func() *concern_report.Report
	kinds     []string
	held      *prometheus.Desc
	unchecked *prometheus.Desc
}
