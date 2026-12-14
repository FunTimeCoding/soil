package unit

import (
	"errors"
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/unit/alert_tester"
	"github.com/prometheus/client_golang/api/prometheus/v1"
	"testing"
	"time"
)

func TestAlertHistoryReachesThirtyDays(t *testing.T) {
	a := alert_tester.New(t)
	s := a.LabelledOverview(map[string]string{"instance": "charlie"})
	h, e := s.AlertHistory(t.Context(), "alfa", alert_tester.ChartNow())
	assert.FatalOnError(t, e)
	assert.True(t, h.Start.Equal(alert_tester.ChartNow().AddDate(0, 0, -30)))
}

func TestAlertHistoryShortRetentionNarrowsWindowAndStep(t *testing.T) {
	a := alert_tester.New(t)
	s := a.LabelledOverview(map[string]string{"instance": "charlie"})
	a.Alfa().Prometheus.SeedStatus(v1.RuntimeinfoResult{StorageRetention: "7d"})
	a.SeedHistory(
		2*time.Minute,
		alert_tester.FiringStream(
			map[string]string{"alertname": "Bravo", "instance": "charlie"},
			alert_tester.ChartNow().Add(-time.Hour),
		),
	)
	h, e := s.AlertHistory(t.Context(), "alfa", alert_tester.ChartNow())
	assert.FatalOnError(t, e)
	assert.True(t, h.Start.Equal(alert_tester.ChartNow().AddDate(0, 0, -7)))
	assert.Count(t, 1, h.Episodes)
}

func TestAlertHistoryRetentionWithSizeRead(t *testing.T) {
	a := alert_tester.New(t)
	s := a.LabelledOverview(map[string]string{"instance": "charlie"})
	a.Alfa().Prometheus.SeedStatus(
		v1.RuntimeinfoResult{StorageRetention: "15d or 50GiB"},
	)
	h, e := s.AlertHistory(t.Context(), "alfa", alert_tester.ChartNow())
	assert.FatalOnError(t, e)
	assert.True(t, h.Start.Equal(alert_tester.ChartNow().AddDate(0, 0, -15)))
}

func TestAlertHistoryLongRetentionKeepsThirtyDays(t *testing.T) {
	a := alert_tester.New(t)
	s := a.LabelledOverview(map[string]string{"instance": "charlie"})
	a.Alfa().Prometheus.SeedStatus(
		v1.RuntimeinfoResult{StorageRetention: "90d"},
	)
	h, e := s.AlertHistory(t.Context(), "alfa", alert_tester.ChartNow())
	assert.FatalOnError(t, e)
	assert.True(t, h.Start.Equal(alert_tester.ChartNow().AddDate(0, 0, -30)))
}

func TestAlertHistorySizeOnlyRetentionKeepsThirtyDays(t *testing.T) {
	a := alert_tester.New(t)
	s := a.LabelledOverview(map[string]string{"instance": "charlie"})
	a.Alfa().Prometheus.SeedStatus(
		v1.RuntimeinfoResult{StorageRetention: "50GiB"},
	)
	h, e := s.AlertHistory(t.Context(), "alfa", alert_tester.ChartNow())
	assert.FatalOnError(t, e)
	assert.True(t, h.Start.Equal(alert_tester.ChartNow().AddDate(0, 0, -30)))
}

func TestAlertHistoryEpisodesSplitAtGaps(t *testing.T) {
	a := alert_tester.New(t)
	s := a.LabelledOverview(map[string]string{"instance": "charlie"})
	now := alert_tester.ChartNow()
	a.SeedHistory(
		5*time.Minute,
		alert_tester.FiringStream(
			map[string]string{"alertname": "Bravo", "instance": "charlie"},
			now.Add(-3*time.Hour),
			now.Add(-175*time.Minute),
			now.Add(-170*time.Minute),
			now.Add(-time.Hour),
			now.Add(-55*time.Minute),
		),
	)
	h, e := s.AlertHistory(t.Context(), "alfa", now)
	assert.FatalOnError(t, e)
	assert.Count(t, 2, h.Episodes)
	assert.True(t, h.Episodes[0].Start.Equal(now.Add(-65*time.Minute)))
	assert.True(t, h.Episodes[0].End.Equal(now.Add(-55*time.Minute)))
	assert.True(t, h.Episodes[1].Start.Equal(now.Add(-185*time.Minute)))
	assert.True(t, h.Episodes[1].End.Equal(now.Add(-170*time.Minute)))
}

func TestAlertHistoryEpisodesPerSeriesNewestFirst(t *testing.T) {
	a := alert_tester.New(t)
	s := a.LabelledOverview(map[string]string{"instance": "charlie"})
	now := alert_tester.ChartNow()
	a.SeedHistory(
		5*time.Minute,
		alert_tester.FiringStream(
			map[string]string{"alertname": "Bravo", "instance": "delta"},
			now.Add(-2*time.Hour),
		),
		alert_tester.FiringStream(
			map[string]string{"alertname": "Bravo", "instance": "echo"},
			now.Add(-time.Hour),
		),
	)
	h, e := s.AlertHistory(t.Context(), "alfa", now)
	assert.FatalOnError(t, e)
	assert.Count(t, 2, h.Episodes)
	assert.String(t, "echo", h.Episodes[0].Labels["instance"])
	assert.String(t, "delta", h.Episodes[1].Labels["instance"])
	assert.String(t, "", h.Episodes[0].Labels["alertstate"])
}

func TestAlertHistoryMarksOwnEpisodes(t *testing.T) {
	a := alert_tester.New(t)
	s := a.LabelledOverview(map[string]string{"instance": "charlie"})
	now := alert_tester.ChartNow()
	a.SeedHistory(
		5*time.Minute,
		alert_tester.FiringStream(
			map[string]string{"alertname": "Bravo", "instance": "charlie"},
			now.Add(-time.Hour),
		),
		alert_tester.FiringStream(
			map[string]string{"alertname": "Bravo", "instance": "foxtrot"},
			now.Add(-2*time.Hour),
		),
	)
	h, e := s.AlertHistory(t.Context(), "alfa", now)
	assert.FatalOnError(t, e)
	assert.Count(t, 2, h.Episodes)
	assert.True(t, h.Episodes[0].Own)
	assert.False(t, h.Episodes[1].Own)
}

func TestAlertHistoryRunningEpisodeFiring(t *testing.T) {
	a := alert_tester.New(t)
	s := a.LabelledOverview(map[string]string{"instance": "charlie"})
	now := alert_tester.ChartNow()
	a.SeedHistory(
		5*time.Minute,
		alert_tester.FiringStream(
			map[string]string{"alertname": "Bravo", "instance": "charlie"},
			now.Add(-5*time.Minute),
			now,
		),
		alert_tester.FiringStream(
			map[string]string{"alertname": "Bravo", "instance": "golf"},
			now.Add(-10*time.Minute),
		),
	)
	h, e := s.AlertHistory(t.Context(), "alfa", now)
	assert.FatalOnError(t, e)
	assert.Count(t, 2, h.Episodes)
	assert.True(t, h.Episodes[0].Firing)
	assert.False(t, h.Episodes[1].Firing)
}

func TestAlertHistoryUnknownAlertNotFound(t *testing.T) {
	a := alert_tester.New(t)
	s := a.LabelledOverview(map[string]string{"instance": "charlie"})
	_, e := s.AlertHistory(t.Context(), "missing", alert_tester.ChartNow())
	assert.True(t, not_found.Is(e))
}

func TestAlertHistoryPrometheusFailureAnswered(t *testing.T) {
	a := alert_tester.New(t)
	s := a.LabelledOverview(map[string]string{"instance": "charlie"})
	a.Alfa().Prometheus.Failure = errors.New("prometheus refused")
	_, e := s.AlertHistory(t.Context(), "alfa", alert_tester.ChartNow())
	assert.Error(t, e)
}

func TestAlertHistoryShortWindowStepRoundsToMinute(t *testing.T) {
	a := alert_tester.New(t)
	s := a.LabelledOverview(map[string]string{"instance": "charlie"})
	a.Alfa().Prometheus.SeedStatus(v1.RuntimeinfoResult{StorageRetention: "2d"})
	a.SeedHistory(
		time.Minute,
		alert_tester.FiringStream(
			map[string]string{"alertname": "Bravo", "instance": "charlie"},
			alert_tester.ChartNow().Add(-time.Hour),
		),
	)
	h, e := s.AlertHistory(t.Context(), "alfa", alert_tester.ChartNow())
	assert.FatalOnError(t, e)
	assert.Count(t, 1, h.Episodes)
}
