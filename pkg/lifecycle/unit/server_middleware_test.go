package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/errors/sentry/reporter/memory"
	"github.com/funtimecoding/soil/pkg/lifecycle/unit/stream_tester"
	"github.com/funtimecoding/soil/pkg/metric"
	"github.com/funtimecoding/soil/pkg/metric/metric_tester"
	"github.com/funtimecoding/soil/pkg/web"
	"net/http"
	"testing"
)

func TestFirstMiddlewareOutermost(t *testing.T) {
	m := metric.New()
	r := stream_tester.New(
		t,
		stream_tester.WithMiddleware(
			m.Traffic,
			web.RecoveryMiddleware(memory.New()),
			func(http.Handler) http.Handler {
				return http.HandlerFunc(
					func(http.ResponseWriter, *http.Request) {
						panic("alfa")
					},
				)
			},
		),
	).Open()
	assert.Integer(t, http.StatusInternalServerError, r.StatusCode)
	assert.Eventually(
		t,
		func() bool {
			return metric_tester.New(t).RequestCount(
				m.Registry(),
				map[string]string{"route": "unmatched", "code": "500"},
			) == 1
		},
	)
}
