package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/identity"
	"github.com/funtimecoding/soil/pkg/metric"
	metricConstant "github.com/funtimecoding/soil/pkg/metric/constant"
	"github.com/funtimecoding/soil/pkg/metric/metric_tester"
	"github.com/funtimecoding/soil/pkg/web/requester"
	"github.com/funtimecoding/soil/pkg/web/requester/request"
	"github.com/funtimecoding/soil/pkg/web/upstream_server"
	"testing"
)

func TestObservedRequesterRecordsUpstream(t *testing.T) {
	s := upstream_server.New(t)
	m := metric.New()
	r := requester.NewAbsolute().WithObserver(m.Upstream(identity.Example()))
	t.Cleanup(r.Close)
	_, e := r.Bytes(t.Context(), request.Absolute(s.URL))
	assert.NoError(t, e)
	assert.Integer(
		t,
		1,
		int(
			metric_tester.New(t).HistogramCount(
				m.Registry(),
				metricConstant.UpstreamMetric,
			),
		),
	)
}
