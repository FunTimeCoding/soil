package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/log/logger"
	"github.com/funtimecoding/soil/pkg/metric/metric_tester"
	"github.com/funtimecoding/soil/pkg/strings/join"
	"github.com/funtimecoding/soil/pkg/tool/gotelemetryd/constant"
	"github.com/funtimecoding/soil/pkg/tool/gotelemetryd/metric"
	"github.com/funtimecoding/soil/pkg/tool/gotelemetryd/unit/base"
	"github.com/funtimecoding/soil/pkg/tool/gotelemetryd/webhook"
	"github.com/funtimecoding/soil/pkg/web/guard"
	"github.com/prometheus/client_golang/prometheus"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestEnvelopeItemWithoutLength(t *testing.T) {
	o := base.New(t)
	assert.Integer(t, http.StatusOK, o.PostEnvelope(base.Envelope("alfa")))
	issues, e := o.Issue().Issues(t.Context())
	assert.NoError(t, e)
	assert.Count(t, 1, issues)
	assert.String(t, "alfa", issues[0].Service)
}

func TestEnvelopeOtherItemsSkipped(t *testing.T) {
	o := base.New(t)
	assert.Integer(
		t,
		http.StatusOK,
		o.PostEnvelope(
			base.Envelope("alfa", `{"type":"session","length":3}`, "a", "b"),
		),
	)
	issues, e := o.Issue().Issues(t.Context())
	assert.NoError(t, e)
	assert.Count(t, 1, issues)
}

func TestBrokenEnvelopeCountedAndUnreported(t *testing.T) {
	o := base.New(t)

	for _, body := range []string{
		"",
		"alfa",
		"{}\nalfa",
		"{}\n{\"type\":\"event\",\"length\":9}\n{}",
		"{}\n{\"type\":\"event\",\"length\":-1}\n{}",
		"{}\n{\"type\":\"event\"}\nalfa",
		join.Empty(
			base.Envelope("alfa"),
			strings.Repeat(" ", constant.EnvelopeSize),
		),
	} {
		assert.Integer(t, http.StatusBadRequest, o.PostEnvelope(body))
	}

	assert.Float(
		t,
		7,
		metric_tester.New(t).Sample(
			o.Registry,
			constant.FailureMetric,
			map[string]string{},
		),
	)
	assert.Count(t, 0, o.Reporter.Events())
	issues, e := o.Issue().Issues(t.Context())
	assert.NoError(t, e)
	assert.Count(t, 0, issues)
}

func TestEnvelopeStoreFailureUnreported(t *testing.T) {
	o := base.New(t)
	o.Served()
	o.Daemon().Close()
	assert.Integer(
		t,
		http.StatusInternalServerError,
		o.PostEnvelope(base.Envelope("alfa")),
	)
	assert.Count(t, 0, o.Reporter.Events())
}

func TestEnvelopePanicStaysInRoute(t *testing.T) {
	r := prometheus.NewRegistry()
	m := http.NewServeMux()
	webhook.New(nil, logger.New(t.Context()), metric.New(r)).Mount(
		guard.New(m, nil),
	)
	w := httptest.NewRecorder()
	m.ServeHTTP(
		w,
		httptest.NewRequestWithContext(
			t.Context(),
			http.MethodPost,
			"/api/1/envelope/",
			strings.NewReader(base.Envelope("alfa")),
		),
	)
	assert.Integer(t, http.StatusInternalServerError, w.Code)
	assert.Float(
		t,
		1,
		metric_tester.New(t).Sample(
			r,
			constant.FailureMetric,
			map[string]string{},
		),
	)
}
