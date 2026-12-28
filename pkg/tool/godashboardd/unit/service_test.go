package unit

import (
	"context"
	"errors"
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/errors/validation"
	"github.com/funtimecoding/soil/pkg/log/logger"
	"github.com/funtimecoding/soil/pkg/operation_clock"
	"github.com/funtimecoding/soil/pkg/prometheus/query_result"
	"github.com/funtimecoding/soil/pkg/tool/godashboardd/unit/service_tester"
	"github.com/prometheus/common/model"
	"testing"
	"time"
)

func TestClickOnBoardLabelIsCounted(t *testing.T) {
	v := service_tester.New(t).Service()
	assert.NoError(t, v.Click(t.Context(), "Grafana"))
	assert.True(t, validation.Is(v.Click(t.Context(), "Invented")))
	summaries, e := v.Summaries(t.Context())
	assert.NoError(t, e)
	assert.Count(t, 1, summaries)
	assert.String(t, "Grafana", summaries[0].Label)
}

func TestClickSummaryCarriesClickTime(t *testing.T) {
	v := service_tester.New(t).Service()
	before := time.Now().Add(-time.Second)
	assert.NoError(t, v.Click(t.Context(), "Grafana"))
	summaries, e := v.Summaries(t.Context())
	assert.NoError(t, e)
	assert.Count(t, 1, summaries)
	assert.True(t, summaries[0].Last.After(before))
}

func TestRefreshFillsEachPanel(t *testing.T) {
	s := service_tester.New(t, service_tester.WithUsage())
	s.Prometheus.SeedResult(
		"count(up == 1)",
		query_result.New(model.Vector{&model.Sample{Value: 7}}, nil, nil),
	)
	s.Usage.Set(12, 3)
	v := s.Service()
	assert.Count(t, 0, v.Refresh(t.Context()))
	values := v.Values()
	assert.String(t, "7", values["Prometheus"][0])
	assert.String(t, "12", values["Nextcloud"][0])
	assert.String(t, "3", values["Nextcloud"][1])
}

func TestEveryRowLabelGetsValue(t *testing.T) {
	v := service_tester.New(
		t,
		service_tester.WithArgocd(),
		service_tester.WithUsage(),
	).Service()
	assert.Count(t, 0, v.Refresh(t.Context()))
	values := v.Values()

	for _, e := range service_tester.FixtureBoard().Entries() {
		assert.Integer(t, len(e.RowLabels()), len(values[e.Label]))
	}

	assert.Count(t, 4, values["Argo CD"])
}

func TestFailingPanelIsReportedAndShownPending(t *testing.T) {
	s := service_tester.New(t, service_tester.WithUsage())
	s.Usage.Failure = errors.New("token expired")
	v := s.Service()
	owned := operation_clock.New(
		"alfa",
		v.Refresh,
		logger.New(t.Context()),
		s.Reporter,
		time.Hour,
	)

	defer owned.Close()
	owned.Poll(t.Context())
	assert.Count(t, 1, s.Reporter.Events())
	assert.StringContains(
		t,
		"token expired",
		s.Reporter.Events()[0].Error.Error(),
	)
	assert.String(t, "–", v.Values()["Nextcloud"][0])
}

func TestInterruptedRefreshNeverQueriesPrometheus(t *testing.T) {
	s := service_tester.New(t, service_tester.WithUsage())
	s.Prometheus.SeedResult(
		"count(up == 1)",
		query_result.New(model.Vector{&model.Sample{Value: 7}}, nil, nil),
	)
	x, cancel := context.WithCancel(t.Context())
	cancel()
	s.Service().Refresh(x)
	assert.Count(t, 0, s.Prometheus.Moments())
}

func TestInterruptedRefreshNeverReadsArgocd(t *testing.T) {
	v := service_tester.New(
		t,
		service_tester.WithArgocd(),
		service_tester.WithUsage(),
	).Service()
	x, cancel := context.WithCancel(t.Context())
	cancel()
	v.Refresh(x)
	assert.Strings(
		t,
		[]string{"–", "–", "–", "–"},
		v.Values()["Argo CD"],
	)
}

func TestInterruptedRefreshNeverReadsUsage(t *testing.T) {
	v := service_tester.New(t, service_tester.WithUsage()).Service()
	x, cancel := context.WithCancel(t.Context())
	cancel()
	v.Refresh(x)
	assert.Strings(t, []string{"–", "–"}, v.Values()["Nextcloud"])
}
