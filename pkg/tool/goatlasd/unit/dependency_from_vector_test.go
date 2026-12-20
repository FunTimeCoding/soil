package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/external/dependency_source"
	"github.com/prometheus/common/model"
	"testing"
)

func TestDependenciesFromVectorKeepOneEdgePerJobAndPeer(t *testing.T) {
	d := dependency_source.FromVector(
		model.Vector{
			{
				Metric: model.Metric{
					"job":  "alfa",
					"peer": "bravo",
					"host": "server.test",
					"pod":  "alfa-1",
				},
			},
			{
				Metric: model.Metric{
					"job":  "alfa",
					"peer": "bravo",
					"host": "server.test",
					"pod":  "alfa-2",
				},
			},
			{Metric: model.Metric{"job": "alfa", "peer": "charlie"}},
			{
				Metric: model.Metric{
					"job":  "delta",
					"peer": "bravo",
					"host": "192.0.2.1",
				},
			},
		},
	)
	assert.Count(t, 2, d)
	assert.String(t, "alfa", d[0].Job)
	assert.String(t, "server.test", d[0].Target)
	assert.String(t, "delta", d[1].Job)
	assert.String(t, "192.0.2.1", d[1].Target)
}
