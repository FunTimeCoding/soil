package metric

import (
	"github.com/funtimecoding/soil/pkg/service_concern/concern_collector"
	"github.com/funtimecoding/soil/pkg/service_concern/concern_tracker"
)

func (m *Metric) TrackConcerns(t *concern_tracker.Tracker) {
	m.registry.MustRegister(concern_collector.New(t.Report, t.Kinds()...))
	m.concerns = t.Report
}
