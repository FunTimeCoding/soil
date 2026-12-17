package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/errors/unavailable"
	"github.com/funtimecoding/soil/pkg/errors/validation"
	"github.com/funtimecoding/soil/pkg/prometheus/alertmanager/alert_filter"
	prometheusConstant "github.com/funtimecoding/soil/pkg/prometheus/constant"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/types/silence_request"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/unit/alert_tester"
	"github.com/funtimecoding/soil/pkg/web/outage_tester"
	"testing"
	"time"
)

func TestAlertsAnswerFromNamedInstance(t *testing.T) {
	s := alert_tester.New(t, alert_tester.WithRefusingBravo()).Service()
	_, _, e := s.Alerts(t.Context(), "alfa", alert_filter.New())
	assert.FatalOnError(t, e)
	_, _, f := s.Alerts(t.Context(), "bravo", alert_filter.New())
	assert.True(t, validation.Is(f))
}

func TestSilencesAnswerFromNamedInstance(t *testing.T) {
	s := alert_tester.New(t, alert_tester.WithRefusingBravo()).Service()
	_, e := s.Silences(t.Context(), "alfa", false, "")
	assert.FatalOnError(t, e)
	_, f := s.Silences(t.Context(), "bravo", false, "")
	assert.True(t, validation.Is(f))
}

func TestCreateSilenceAnswersFromNamedInstance(t *testing.T) {
	s := alert_tester.New(t, alert_tester.WithRefusingBravo()).Service()
	_, e := s.CreateSilence(t.Context(), "alfa", "Watchdog", nil, "", time.Hour)
	assert.FatalOnError(t, e)
	_, f := s.CreateSilence(
		t.Context(),
		"bravo",
		"Watchdog",
		nil,
		"",
		time.Hour,
	)
	assert.True(t, validation.Is(f))
}

func TestDeleteSilenceAnswersFromNamedInstance(t *testing.T) {
	s := alert_tester.New(t, alert_tester.WithRefusingBravo()).Service()
	assert.FatalOnError(t, s.DeleteSilence(t.Context(), "alfa", "silence-1"))
	assert.True(
		t,
		validation.Is(s.DeleteSilence(t.Context(), "bravo", "silence-1")),
	)
}

func TestStatusAnswersFromNamedInstance(t *testing.T) {
	s := alert_tester.New(t, alert_tester.WithRefusingBravo()).Service()
	_, e := s.Status(t.Context(), "alfa")
	assert.FatalOnError(t, e)
	_, f := s.Status(t.Context(), "bravo")
	assert.True(t, validation.Is(f))
}

func TestAlertsReadTheirRulesFromPrometheusPeer(t *testing.T) {
	o := alert_tester.New(t)
	o.Alfa().Prometheus.Failure = validation.New("bad rules request")
	s := o.Service()
	_, _, e := s.Alerts(t.Context(), "alfa", alert_filter.New())
	assert.True(t, validation.Is(e))
}

func TestCreateSilenceReadsItsRulesFromPrometheusPeer(t *testing.T) {
	o := alert_tester.New(t)
	o.Alfa().Prometheus.Failure = validation.New("bad rules request")
	s := o.Service()
	_, e := s.CreateSilence(t.Context(), "alfa", "Watchdog", nil, "", time.Hour)
	assert.True(t, validation.Is(e))
}

func TestPrometheusOutageLeavesAlertmanagerAnswering(t *testing.T) {
	o := alert_tester.New(t)
	o.Alfa().Prometheus.Failure = outage_tester.RefusedDial()
	s := o.Service()
	_, _, e := s.Alerts(t.Context(), "alfa", alert_filter.New())
	assert.True(t, unavailable.Is(e))
	assert.StringContains(t, "prometheus:alfa unreachable since", e.Error())
	_, f := s.Silences(t.Context(), "alfa", false, "")
	assert.FatalOnError(t, f)
}

func TestUnreachableAlertmanagerFailsFastWithoutBeingAskedAgain(t *testing.T) {
	o := alert_tester.New(t)
	o.Alfa().Alertmanager.Fail(outage_tester.RefusedDial())
	s := o.Service()
	_, e := s.Silences(t.Context(), "alfa", false, "")
	assert.True(t, unavailable.Is(e))
	o.Alfa().Alertmanager.Fail(nil)
	_, f := s.Silences(t.Context(), "alfa", false, "")
	assert.True(t, unavailable.Is(f))
	assert.StringContains(t, "alertmanager:alfa unreachable since", f.Error())
}

func TestSilencesFilterOnRuleName(t *testing.T) {
	s := alert_tester.New(t).Serving(
		prometheusConstant.FixtureNarrowedSilences,
		"[]",
	)
	silences, e := s.Silences(t.Context(), "alfa", false, "Hotel")
	assert.FatalOnError(t, e)
	assert.Count(t, 1, silences)
}

func TestSilencesFilterOnMatcher(t *testing.T) {
	s := alert_tester.New(t).Serving(
		prometheusConstant.FixtureNarrowedSilences,
		"[]",
	)
	silences, e := s.Silences(t.Context(), "alfa", false, "quebec")
	assert.FatalOnError(t, e)
	assert.Count(t, 1, silences)
}

func TestSilencesFilterWithoutMatch(t *testing.T) {
	s := alert_tester.New(t).Serving(
		prometheusConstant.FixtureNarrowedSilences,
		"[]",
	)
	silences, e := s.Silences(t.Context(), "alfa", false, "zulu")
	assert.FatalOnError(t, e)
	assert.Count(t, 0, silences)
}

func TestSetSilenceNeedsAlert(t *testing.T) {
	s := alert_tester.New(t).Service()
	_, e := s.SetSilence(
		t.Context(),
		"alfa",
		silence_request.New("", "", "", ""),
	)
	assert.True(t, validation.Is(e))
}

func TestSetSilenceRefusesInvalidDuration(t *testing.T) {
	s := alert_tester.New(t).Service()
	_, e := s.SetSilence(
		t.Context(),
		"alfa",
		silence_request.New("Watchdog", "", "", "soon"),
	)
	assert.True(t, validation.Is(e))
	assert.StringContains(t, "invalid duration", e.Error())
}
