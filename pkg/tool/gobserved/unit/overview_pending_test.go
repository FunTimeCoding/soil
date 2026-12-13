package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/event/mock_notifier"
	"github.com/funtimecoding/soil/pkg/prometheus/alertmanager/silence"
	prometheusConstant "github.com/funtimecoding/soil/pkg/prometheus/constant"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/unit/alert_tester"
	"github.com/prometheus/client_golang/api/prometheus/v1"
	"testing"
	"time"
)

func TestOverviewKeepsPendingSoonestFirst(t *testing.T) {
	a := alert_tester.New(t)
	since := time.Date(2026, 1, 1, 10, 0, 0, 0, time.UTC)
	a.Alfa().Prometheus.SeedRule(
		alert_tester.PendingRule(
			"Hotel",
			prometheusConstant.WarningSeverity,
			10*time.Minute,
			v1.AlertStatePending,
			since,
			"india",
		),
	)
	a.Alfa().Prometheus.SeedRule(
		alert_tester.PendingRule(
			"Juliett",
			prometheusConstant.CriticalSeverity,
			5*time.Minute,
			v1.AlertStatePending,
			since,
			"kilo",
		),
	)
	s := a.Overview(mock_notifier.New(), "alfa")
	assert.Count(t, 0, s.Refresh(t.Context()))
	p := s.Current().Pending
	assert.Count(t, 2, p)
	assert.String(t, "Juliett", p[0].Rule)
	assert.String(t, "critical", p[0].Severity)
	assert.String(t, "kilo", p[0].Labels["instance"])
	assert.String(t, "2026-01-01T10:05:00Z", p[0].Fires.Format(time.RFC3339))
	assert.String(t, "Hotel", p[1].Rule)
}

func TestOverviewLeavesOutPendingFasterThanPoll(t *testing.T) {
	a := alert_tester.New(t)
	a.Alfa().Prometheus.SeedRule(
		alert_tester.PendingRule(
			"Lima",
			prometheusConstant.WarningSeverity,
			10*time.Second,
			v1.AlertStatePending,
			time.Now(),
			"mike",
		),
	)
	s := a.Overview(mock_notifier.New(), "alfa")
	s.Refresh(t.Context())
	assert.Count(t, 0, s.Current().Pending)
}

func TestOverviewLeavesOutUnratedAndFiringFromPending(t *testing.T) {
	a := alert_tester.New(t)
	a.Alfa().Prometheus.SeedRule(
		alert_tester.PendingRule(
			"November",
			prometheusConstant.NoneSeverity,
			10*time.Minute,
			v1.AlertStatePending,
			time.Now(),
			"oscar",
		),
	)
	a.Alfa().Prometheus.SeedRule(
		alert_tester.PendingRule(
			"Papa",
			prometheusConstant.WarningSeverity,
			10*time.Minute,
			v1.AlertStateFiring,
			time.Now(),
			"quebec",
		),
	)
	s := a.Overview(mock_notifier.New(), "alfa")
	s.Refresh(t.Context())
	assert.Count(t, 0, s.Current().Pending)
}

func TestOverviewNotifiesNewPending(t *testing.T) {
	a := alert_tester.New(t)
	n := mock_notifier.New()
	s := a.Overview(n, "alfa")
	s.Refresh(t.Context())
	assert.Integer(t, 1, n.Notified)
	a.Alfa().Prometheus.SeedRule(
		alert_tester.PendingRule(
			"Romeo",
			prometheusConstant.WarningSeverity,
			10*time.Minute,
			v1.AlertStatePending,
			time.Now(),
			"sierra",
		),
	)
	s.Refresh(t.Context())
	assert.Integer(t, 2, n.Notified)
	s.Refresh(t.Context())
	assert.Integer(t, 2, n.Notified)
}

func TestOverviewReadsSilencesWithTheirInstance(t *testing.T) {
	a := alert_tester.New(t)
	a.Alfa().Alertmanager.Seeded = []*silence.Silence{
		alert_tester.ActiveSilence("tango", "Uniform"),
	}
	n := mock_notifier.New()
	s := a.Overview(n, "alfa")
	s.Refresh(t.Context())
	assert.Count(t, 1, s.Current().Silences)
	assert.String(t, "alfa", s.Current().SilenceOrigin["tango"])
	a.Alfa().Alertmanager.Seeded = nil
	s.Refresh(t.Context())
	assert.Integer(t, 2, n.Notified)
}
