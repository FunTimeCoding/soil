package metric

import (
	"github.com/funtimecoding/soil/pkg/service_concern/concern_collector"
	"github.com/funtimecoding/soil/pkg/service_concern/concern_report"
)

func (m *Metric) Concerns(
	report func() *concern_report.Report,
	kinds ...string,
) {
	m.registry.MustRegister(concern_collector.New(report, kinds...))
	m.concerns = report
}
