package unit

import (
	"errors"
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"github.com/funtimecoding/soil/pkg/prometheus/query_result"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/unit/alert_tester"
	"github.com/prometheus/common/model"
	"testing"
	"time"
)

func TestAlertChartKeepsCarriedSeries(t *testing.T) {
	a := alert_tester.New(t)
	s := a.ChartOverview(
		"hotel > 1",
		alert_tester.ChartNow().Add(-10*time.Minute),
	)
	a.Alfa().Prometheus.SeedResult(
		"hotel",
		query_result.New(
			model.Matrix{
				alert_tester.Stream(
					map[string]string{
						"__name__": "hotel",
						"instance": "charlie",
					},
					alert_tester.ChartNow(),
					3,
				),
				alert_tester.Stream(
					map[string]string{"__name__": "hotel", "instance": "kilo"},
					alert_tester.ChartNow(),
					9,
				),
			},
			nil,
			nil,
		),
	)
	c, e := s.AlertCharts(t.Context(), "alfa", alert_tester.ChartNow())
	assert.FatalOnError(t, e)
	assert.Count(t, 1, c)
	assert.Count(t, 1, c[0].Left)
	assert.String(t, "charlie", string(c[0].Left[0].Metric["instance"]))
	assert.True(t, c[0].Comparison.Constant)
	assert.Count(t, 0, c[0].Right)
}

func TestAlertChartSeriesThresholdQueried(t *testing.T) {
	a := alert_tester.New(t)
	s := a.ChartOverview(
		"hotel != india",
		alert_tester.ChartNow().Add(-10*time.Minute),
	)
	a.Alfa().Prometheus.SeedResult(
		"india",
		query_result.New(
			model.Matrix{
				alert_tester.Stream(
					map[string]string{"instance": "charlie"},
					alert_tester.ChartNow(),
					2,
				),
			},
			nil,
			nil,
		),
	)
	c, e := s.AlertCharts(t.Context(), "alfa", alert_tester.ChartNow())
	assert.FatalOnError(t, e)
	assert.Count(t, 1, c[0].Right)
}

func TestAlertChartPerComparison(t *testing.T) {
	s := alert_tester.New(t).ChartOverview(
		"hotel > 1 or juliett < 2",
		alert_tester.ChartNow().Add(-10*time.Minute),
	)
	c, e := s.AlertCharts(t.Context(), "alfa", alert_tester.ChartNow())
	assert.FatalOnError(t, e)
	assert.Count(t, 2, c)
	assert.String(t, "juliett", c[1].Comparison.Left)
}

func TestAlertChartAbsentNone(t *testing.T) {
	s := alert_tester.New(t).ChartOverview(
		"absent(hotel)",
		alert_tester.ChartNow().Add(-10*time.Minute),
	)
	c, e := s.AlertCharts(t.Context(), "alfa", alert_tester.ChartNow())
	assert.FatalOnError(t, e)
	assert.Count(t, 0, c)
}

func TestAlertChartYoungAlertLeadsByHour(t *testing.T) {
	s := alert_tester.New(t).ChartOverview(
		"hotel > 1",
		alert_tester.ChartNow().Add(-10*time.Minute),
	)
	c, e := s.AlertCharts(t.Context(), "alfa", alert_tester.ChartNow())
	assert.FatalOnError(t, e)
	assert.String(
		t,
		"2026-12-14T16:50:00Z",
		c[0].Start.UTC().Format(time.RFC3339),
	)
}

func TestAlertChartOldAlertReachesDay(t *testing.T) {
	s := alert_tester.New(t).ChartOverview(
		"hotel > 1",
		alert_tester.ChartNow().Add(-72*time.Hour),
	)
	c, e := s.AlertCharts(t.Context(), "alfa", alert_tester.ChartNow())
	assert.FatalOnError(t, e)
	assert.String(
		t,
		"2026-12-13T18:00:00Z",
		c[0].Start.UTC().Format(time.RFC3339),
	)
}

func TestAlertChartUnknownAlertNotFound(t *testing.T) {
	s := alert_tester.New(t).ChartOverview(
		"hotel > 1",
		alert_tester.ChartNow().Add(-10*time.Minute),
	)
	_, e := s.AlertCharts(t.Context(), "missing", alert_tester.ChartNow())
	assert.True(t, not_found.Is(e))
}

func TestAlertChartQueryFailureAnswered(t *testing.T) {
	a := alert_tester.New(t)
	s := a.ChartOverview(
		"hotel > 1",
		alert_tester.ChartNow().Add(-10*time.Minute),
	)
	a.Alfa().Prometheus.Failure = errors.New("prometheus refused")
	_, e := s.AlertCharts(t.Context(), "alfa", alert_tester.ChartNow())
	assert.Error(t, e)
}
