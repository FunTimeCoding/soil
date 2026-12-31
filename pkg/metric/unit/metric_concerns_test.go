package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/metric"
	"github.com/funtimecoding/soil/pkg/metric/metric_tester"
	"github.com/funtimecoding/soil/pkg/service_concern/concern"
	"github.com/funtimecoding/soil/pkg/service_concern/concern_client"
	"github.com/funtimecoding/soil/pkg/service_concern/concern_tracker"
	serviceConcernConstant "github.com/funtimecoding/soil/pkg/service_concern/constant"
	timeConstant "github.com/funtimecoding/soil/pkg/time/constant"
	"github.com/funtimecoding/soil/pkg/web/guard"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestConcernsReadBesideMetricsByClient(t *testing.T) {
	a := concern_tracker.New(
		time.Now,
		"https://alfa.example",
		concern_tracker.WithKind("alfa_waiting", 0),
		concern_tracker.WithKind("bravo_waiting", 0),
	)
	a.Put(
		"alfa_waiting",
		serviceConcernConstant.EmptySource,
		[]*concern.Concern{
			concern.New(
				"alfa_waiting",
				"one",
				"because",
				timeConstant.ClockTesterStart,
				"https://alfa.example/1",
			),
		},
	)
	a.Uncheck("bravo_waiting", serviceConcernConstant.EmptySource, "away")
	m := metric.New()
	m.TrackConcerns(a)
	assert.Float(
		t,
		1,
		metric_tester.New(t).Sample(
			m.Registry(),
			serviceConcernConstant.Metric,
			map[string]string{serviceConcernConstant.KindLabel: "alfa_waiting"},
		),
	)
	x := http.NewServeMux()
	m.Mount(guard.New(x, nil))
	s := httptest.NewServer(x)
	defer s.Close()
	c := concern_client.New()
	defer c.Close()
	actual, e := c.Report(t.Context(), strings.TrimPrefix(s.URL, "http://"))
	assert.NoError(t, e)
	assert.Any(t, a.Report(), actual)
}

func TestConcernsAbsentWithoutAny(t *testing.T) {
	x := http.NewServeMux()
	metric.New().Mount(guard.New(x, nil))
	r := httptest.NewRecorder()
	x.ServeHTTP(
		r,
		httptest.NewRequest(http.MethodGet, serviceConcernConstant.Path, nil),
	)
	assert.Integer(t, http.StatusNotFound, r.Code)
}
