package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/unit/alert_tester"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/unit/base"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/unit/metric_tester"
	"go.uber.org/goleak"
	"testing"
)

func TestDaemonOneGuardPerPrometheus(t *testing.T) {
	s := base.New(
		t,
		base.WithSkipGrafana(),
		base.WithMetric(metric_tester.WithInstances("alfa", "bravo")),
	)
	assert.Count(t, 2, s.Daemon().Workers())
}

func TestDaemonAlertmanagerPrometheusAndLokiGuardsBesideAlertClock(
	t *testing.T,
) {
	s := base.New(
		t,
		base.WithSkipGrafana(),
		base.WithAlert(alert_tester.WithInstances("alfa", "bravo")),
	)
	assert.Count(t, 7, s.Daemon().Workers())
}

func TestDaemonGrafanaGuardBesideApplyClock(t *testing.T) {
	assert.Count(t, 2, base.New(t).Daemon().Workers())
}

func TestDaemonReadOnlyGrafanaWithoutClock(t *testing.T) {
	s := base.New(t, base.WithReadOnly())
	assert.Count(t, 1, s.Daemon().Workers())
}

func TestClosingDaemonClosesEveryClient(t *testing.T) {
	s := base.New(
		t,
		base.WithMetric(metric_tester.WithInstances("alfa", "bravo")),
		base.WithAlert(alert_tester.WithInstances("charlie")),
	)
	s.Daemon().Close()
	assert.Integer(t, 1, s.Metric.Alfa().Closed)
	assert.Integer(t, 1, s.Metric.Bravo().Closed)
	assert.Integer(t, 1, s.Alert.Instance("charlie").Alertmanager.Closed)
	assert.Integer(t, 1, s.Alert.Instance("charlie").Prometheus.Closed)
}

func TestDaemonLeavesNothingRunning(t *testing.T) {
	s := base.New(
		t,
		base.WithMetric(metric_tester.WithInstances("alfa")),
		base.WithAlert(alert_tester.WithInstances("bravo")),
	)
	before := goleak.IgnoreCurrent()
	d := s.Daemon()
	workers := d.Workers()

	for _, w := range workers {
		w.Start(t.Context())
	}

	for _, w := range workers {
		w.Close()
	}

	d.Close()
	goleak.VerifyNone(t, before)
}
