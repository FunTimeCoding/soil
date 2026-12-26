package unit

import (
	"context"
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/errors/sentry/reporter/memory"
	"github.com/funtimecoding/soil/pkg/metric"
	"github.com/funtimecoding/soil/pkg/metric/constant"
	"github.com/funtimecoding/soil/pkg/metric/metric_tester"
	"github.com/funtimecoding/soil/pkg/web"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestTrafficCountsRequestByRoutePattern(t *testing.T) {
	m := metric.New()
	x := http.NewServeMux()
	x.HandleFunc(
		"GET /paper/{name}",
		func(
			w http.ResponseWriter,
			_ *http.Request,
		) {
			w.WriteHeader(http.StatusNotFound)
		},
	)
	h := m.Traffic(x)

	for _, path := range []string{"/paper/alfa", "/paper/bravo"} {
		h.ServeHTTP(
			httptest.NewRecorder(),
			httptest.NewRequest(http.MethodGet, path, nil),
		)
	}

	assert.Any(
		t,
		uint64(2),
		metric_tester.New(t).RequestCount(
			m.Registry(),
			map[string]string{"route": "GET /paper/{name}", "code": "404"},
		),
	)
}

func TestTrafficCountsRecoveredPanic(t *testing.T) {
	m := metric.New()
	x := http.NewServeMux()
	x.HandleFunc(
		"GET /alfa",
		func(http.ResponseWriter, *http.Request) { panic("bravo") },
	)
	m.Traffic(web.RecoveryMiddleware(memory.New())(x)).ServeHTTP(
		httptest.NewRecorder(),
		httptest.NewRequest(http.MethodGet, "/alfa", nil),
	)
	assert.Any(
		t,
		uint64(1),
		metric_tester.New(t).RequestCount(
			m.Registry(),
			map[string]string{"route": "GET /alfa", "code": "500"},
		),
	)
}

func TestTrafficCountsCallerLeft(t *testing.T) {
	m := metric.New()
	c, cancel := context.WithCancel(t.Context())
	cancel()
	m.Traffic(
		http.HandlerFunc(func(http.ResponseWriter, *http.Request) {}),
	).ServeHTTP(
		httptest.NewRecorder(),
		httptest.NewRequest(http.MethodGet, "/", nil).WithContext(c),
	)
	assert.Any(
		t,
		uint64(1),
		metric_tester.New(t).RequestCount(
			m.Registry(),
			map[string]string{"route": "unmatched", "code": "499"},
		),
	)
}

func TestTrafficCountsStreamApart(t *testing.T) {
	m := metric.New()
	s := metric_tester.New(t)
	stream := map[string]string{"route": "/alfa"}
	x := http.NewServeMux()
	x.HandleFunc(
		"/alfa",
		func(
			w http.ResponseWriter,
			_ *http.Request,
		) {
			w.Header().Set("Content-Type", "text/event-stream")
			w.WriteHeader(http.StatusOK)
			assert.Float(
				t,
				float64(1),
				s.Sample(m.Registry(), constant.TrafficOpenMetric, stream),
			)
		},
	)
	h := m.Traffic(x)
	h.ServeHTTP(
		httptest.NewRecorder(),
		httptest.NewRequest(http.MethodGet, "/alfa", nil),
	)
	assert.Float(
		t,
		float64(1),
		s.Sample(m.Registry(), constant.TrafficOpenedMetric, stream),
	)
	assert.Float(
		t,
		float64(0),
		s.Sample(m.Registry(), constant.TrafficOpenMetric, stream),
	)
	answered := map[string]string{"route": "/alfa", "code": "200"}
	assert.Any(t, uint64(0), s.RequestCount(m.Registry(), answered))
}

func TestTrafficCountsStreamedAnswerAsRequest(t *testing.T) {
	m := metric.New()
	x := http.NewServeMux()
	x.HandleFunc(
		"/mcp",
		func(
			w http.ResponseWriter,
			_ *http.Request,
		) {
			w.Header().Set("Content-Type", "text/event-stream")
			w.WriteHeader(http.StatusOK)
		},
	)
	m.Traffic(x).ServeHTTP(
		httptest.NewRecorder(),
		httptest.NewRequest(http.MethodPost, "/mcp", nil),
	)
	assert.Any(
		t,
		uint64(1),
		metric_tester.New(t).RequestCount(
			m.Registry(),
			map[string]string{"route": "/mcp", "code": "200"},
		),
	)
}

func TestTrafficCountsWebSocketAsStream(t *testing.T) {
	m := metric.New()
	m.Traffic(
		http.HandlerFunc(
			func(
				w http.ResponseWriter,
				_ *http.Request,
			) {
				w.WriteHeader(http.StatusSwitchingProtocols)
			},
		),
	).ServeHTTP(
		httptest.NewRecorder(),
		httptest.NewRequest(http.MethodGet, "/", nil),
	)
	assert.Float(
		t,
		float64(1),
		metric_tester.New(t).Sample(
			m.Registry(),
			constant.TrafficOpenedMetric,
			map[string]string{"route": "unmatched"},
		),
	)
}
