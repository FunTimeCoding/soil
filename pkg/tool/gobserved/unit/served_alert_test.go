package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"github.com/funtimecoding/soil/pkg/errors/validation"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/generated/client"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/unit/alert_tester"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/unit/base"
	"testing"
)

func TestServedAlertsRoundTrip(t *testing.T) {
	s := base.New(t, base.WithoutGrafana(), base.WithAlert())
	v, e := s.DaemonClient().GetAlerts(t.Context(), &client.GetAlertsParams{})
	assert.FatalOnError(t, e)
	assert.Integer(t, 0, v.Total)
	assert.NotNil(t, v.Alerts)
}

func TestServedAlertsNeedInstanceWhereSeveral(t *testing.T) {
	s := base.New(
		t,
		base.WithoutGrafana(),
		base.WithAlert(alert_tester.WithInstances("alfa", "bravo")),
	)
	_, e := s.DaemonClient().GetAlerts(t.Context(), &client.GetAlertsParams{})
	assert.FatalNotNil(t, e)
	assert.StringContains(t, "no instance selected", e.Error())
	v, f := s.DaemonClient().GetAlerts(
		t.Context(),
		&client.GetAlertsParams{Instance: new("bravo")},
	)
	assert.FatalOnError(t, f)
	assert.Integer(t, 0, v.Total)
}

func TestServedSilencesRoundTrip(t *testing.T) {
	s := base.New(t, base.WithoutGrafana(), base.WithAlert())
	v, e := s.DaemonClient().GetSilences(
		t.Context(),
		&client.GetSilencesParams{},
	)
	assert.FatalOnError(t, e)
	assert.Integer(t, 0, v.Total)
	assert.NotNil(t, v.Silences)
}

func TestServedSilencePosted(t *testing.T) {
	s := base.New(t, base.WithoutGrafana(), base.WithAlert())
	_, e := s.DaemonClient().PostSilence(
		t.Context(),
		"",
		client.SilenceRequest{Alert: "Watchdog"},
	)
	assert.FatalOnError(t, e)
}

func TestServedSilenceInvalidMatchersRefused(t *testing.T) {
	s := base.New(t, base.WithoutGrafana(), base.WithAlert())
	_, e := s.DaemonClient().PostSilence(
		t.Context(),
		"",
		client.SilenceRequest{
			Alert:    "Watchdog",
			Matchers: new(`instance="kilo`),
		},
	)
	assert.True(t, validation.Is(e))
	assert.StringContains(t, "invalid matchers", e.Error())
}

func TestServedSilenceDeleted(t *testing.T) {
	s := base.New(t, base.WithoutGrafana(), base.WithAlert())
	assert.FatalOnError(
		t,
		s.DaemonClient().DeleteSilence(t.Context(), "", "lima"),
	)
}

func TestServedRulesRoundTrip(t *testing.T) {
	s := base.New(t, base.WithoutGrafana(), base.WithMetric())
	s.Metric.SeedDirectory()
	alerting, e := s.DaemonClient().GetRules(
		t.Context(),
		&client.GetRulesParams{},
	)
	assert.FatalOnError(t, e)
	assert.Integer(t, 1, alerting.Total)
	assert.String(t, "Hotel", alerting.Rules[0].Name)
	every, f := s.DaemonClient().GetRules(
		t.Context(),
		&client.GetRulesParams{Type: new("all")},
	)
	assert.FatalOnError(t, f)
	assert.Integer(t, 2, every.Total)
}

func TestServedRulesWithoutRulesAnswerEmptyList(t *testing.T) {
	s := base.New(t, base.WithoutGrafana(), base.WithMetric())
	v, e := s.DaemonClient().GetRules(t.Context(), &client.GetRulesParams{})
	assert.FatalOnError(t, e)
	assert.Integer(t, 0, v.Total)
	assert.NotNil(t, v.Rules)
}

func TestServedRulesSkipInstancesWithoutPrometheus(t *testing.T) {
	s := base.New(t, base.WithMetric())
	s.Metric.SeedDirectory()
	v, e := s.DaemonClient().GetRules(t.Context(), &client.GetRulesParams{})
	assert.FatalOnError(t, e)
	assert.Integer(t, 1, v.Total)
}

func TestServedRulesInvalidTypeRefused(t *testing.T) {
	s := base.New(t, base.WithoutGrafana(), base.WithMetric())
	_, e := s.DaemonClient().GetRules(
		t.Context(),
		&client.GetRulesParams{Type: new("mike")},
	)
	assert.True(t, validation.Is(e))
	assert.StringContains(t, "invalid type", e.Error())
}

func TestServedDashboardsWithoutGrafanaNotFound(t *testing.T) {
	s := base.New(t, base.WithoutGrafana(), base.WithMetric())
	_, e := s.DaemonClient().GetDashboards(t.Context(), "")
	assert.True(t, not_found.Is(e))
}
