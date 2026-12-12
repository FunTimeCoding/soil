package unit

import (
	"errors"
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/event/mock_notifier"
	"github.com/funtimecoding/soil/pkg/prometheus/alertmanager/alert"
	prometheusConstant "github.com/funtimecoding/soil/pkg/prometheus/constant"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/service/overview"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/unit/alert_tester"
	"testing"
)

func TestOverviewNotifiesFirstReadAndChangesOnly(t *testing.T) {
	a := alert_tester.New(t)
	n := mock_notifier.New()
	s := overview.New(a.Service(), []string{"alfa"}, n)
	assert.Count(t, 0, s.Refresh(t.Context()))
	assert.Integer(t, 1, n.Notified)
	s.Refresh(t.Context())
	assert.Integer(t, 1, n.Notified)
	a.Alfa().Alertmanager.Add(
		alert.NewBasic(
			"bravo",
			"Charlie",
			prometheusConstant.WarningSeverity,
			"",
		),
	)
	s.Refresh(t.Context())
	assert.Integer(t, 2, n.Notified)
	assert.Count(t, 1, s.Current().Alerts)
}

func TestOverviewUnreachableAlertmanagerShownDown(t *testing.T) {
	a := alert_tester.New(t, alert_tester.WithRefusingBravo())
	s := overview.New(
		a.Service(),
		[]string{"alfa", "bravo"},
		mock_notifier.New(),
	)
	assert.Count(t, 1, s.Refresh(t.Context()))
	assert.Strings(t, []string{"bravo"}, s.Current().Down)
}

func TestOverviewReadsAlertsWithPrometheusDown(t *testing.T) {
	a := alert_tester.New(t)
	a.Alfa().Alertmanager.Add(
		alert.NewBasic("delta", "Echo", prometheusConstant.CriticalSeverity, ""),
	)
	a.Alfa().Prometheus.Failure = errors.New("prometheus refused")
	s := overview.New(a.Service(), []string{"alfa"}, mock_notifier.New())
	assert.Count(t, 0, s.Refresh(t.Context()))
	assert.Count(t, 1, s.Current().Alerts)
}

func TestOverviewOrdersCriticalFirst(t *testing.T) {
	a := alert_tester.New(t)
	a.Alfa().Alertmanager.Add(
		alert.NewBasic(
			"foxtrot",
			"Golf",
			prometheusConstant.WarningSeverity,
			"",
		),
	)
	a.Alfa().Alertmanager.Add(
		alert.NewBasic(
			"hotel",
			"India",
			prometheusConstant.CriticalSeverity,
			"",
		),
	)
	a.Alfa().Alertmanager.Add(alert.NewBasic("juliett", "Kilo", "custom", ""))
	s := overview.New(a.Service(), []string{"alfa"}, mock_notifier.New())
	s.Refresh(t.Context())
	v := s.Current().Alerts
	assert.String(t, "India", v[0].Name)
	assert.String(t, "Golf", v[1].Name)
	assert.String(t, "Kilo", v[2].Name)
}

func TestOverviewNotifiesAlertReplacedAtSameCount(t *testing.T) {
	a := alert_tester.New(t)
	n := mock_notifier.New()
	s := overview.New(a.Service(), []string{"alfa"}, n)
	a.Alfa().Alertmanager.Add(
		alert.NewBasic(
			"lima",
			"Uniform",
			prometheusConstant.WarningSeverity,
			"",
		),
	)
	s.Refresh(t.Context())
	a.Alfa().Alertmanager.Remove("lima")
	a.Alfa().Alertmanager.Add(
		alert.NewBasic(
			"victor",
			"Oscar",
			prometheusConstant.WarningSeverity,
			"",
		),
	)
	s.Refresh(t.Context())
	assert.Integer(t, 2, n.Notified)
}

func TestFiringLeavesUnratedAlertsOut(t *testing.T) {
	a := alert_tester.New(t)
	_, e := a.Serving("[]", "[]").Firing(t.Context(), "alfa")
	assert.FatalOnError(t, e)
	assert.Count(t, 1, a.Asked)
	assert.Strings(t, []string{`severity!="none"`}, a.Asked[0]["filter"])
}
