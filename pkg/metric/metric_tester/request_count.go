package metric_tester

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/prometheus/client_golang/prometheus"
	"maps"
)

func (o *Tester) RequestCount(
	r *prometheus.Registry,
	labels map[string]string,
) uint64 {
	o.t.Helper()
	families, e := r.Gather()
	assert.NoError(o.t, e)

	for _, f := range families {
		if f.GetName() != "served_request_duration_seconds" {
			continue
		}

		for _, m := range f.GetMetric() {
			found := map[string]string{}

			for _, l := range m.GetLabel() {
				found[l.GetName()] = l.GetValue()
			}

			if maps.Equal(found, labels) {
				return m.GetHistogram().GetSampleCount()
			}
		}
	}

	return 0
}
