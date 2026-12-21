package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/prometheus/alertmanager/alert"
	prometheusConstant "github.com/funtimecoding/soil/pkg/prometheus/constant"
	"github.com/funtimecoding/soil/pkg/tool/goalertlogd/constant"
	"github.com/funtimecoding/soil/pkg/tool/goalertlogd/unit/observer_tester"
	"github.com/funtimecoding/soil/pkg/tool/goalertlogd/unit/service_tester"
	"testing"
)

func TestPollSavesNewAlert(t *testing.T) {
	o := observer_tester.New(t)
	o.Alertmanager.Add(
		alert.NewBasic(
			"abc123",
			"HighMemory",
			prometheusConstant.CriticalSeverity,
			"Memory above 90%",
		),
	)
	o.Observer.Poll(t.Context())
	records := o.Alerts("HighMemory")
	assert.Count(t, 1, records)
	assert.String(t, "abc123", records[0].Fingerprint)
	assert.String(t, "critical", records[0].Severity)
	assert.Nil(t, records[0].End)
}

func TestPollResolvesRemovedAlert(t *testing.T) {
	o := observer_tester.New(t)
	o.Alertmanager.Add(
		alert.NewBasic(
			"abc123",
			"HighMemory",
			prometheusConstant.CriticalSeverity,
			"",
		),
	)
	o.Observer.Poll(t.Context())
	o.Alertmanager.Remove("abc123")
	o.Observer.Poll(t.Context())
	records := o.Alerts("HighMemory")
	assert.Count(t, 1, records)
	assert.NotNil(t, records[0].End)
}

func TestPollIgnoresDuplicateFiring(t *testing.T) {
	o := observer_tester.New(t)
	o.Alertmanager.Add(
		alert.NewBasic(
			"abc123",
			"HighMemory",
			prometheusConstant.CriticalSeverity,
			"",
		),
	)
	o.Observer.Poll(t.Context())
	o.Observer.Poll(t.Context())
	o.Observer.Poll(t.Context())
	assert.Count(t, 1, o.Alerts("HighMemory"))
}

func TestPollIgnoresDuplicateInResponse(t *testing.T) {
	o := observer_tester.New(t)
	o.Alertmanager.Add(
		alert.NewBasic(
			"abc123",
			"HighMemory",
			prometheusConstant.CriticalSeverity,
			"",
		),
	)
	o.Alertmanager.Add(
		alert.NewBasic(
			"abc123",
			"HighMemory",
			prometheusConstant.CriticalSeverity,
			"",
		),
	)
	o.Observer.Poll(t.Context())
	assert.Count(t, 1, o.Alerts("HighMemory"))
}

func TestRestartPollKeepsFiringOpen(t *testing.T) {
	o := observer_tester.New(t)
	o.Alertmanager.Add(
		alert.NewBasic(
			"abc123",
			"HighMemory",
			prometheusConstant.CriticalSeverity,
			"",
		),
	)
	o.Observer.Poll(t.Context())
	fresh := o.Restart()
	fresh.Observer.Poll(t.Context())
	assert.Integer(t, 1, fresh.Firing())
	records := fresh.Alerts("HighMemory")
	assert.Count(t, 1, records)
	assert.Nil(t, records[0].End)
}

func TestRestartPollResolvesGone(t *testing.T) {
	o := observer_tester.New(t)
	o.Alertmanager.Add(
		alert.NewBasic(
			"abc123",
			"HighMemory",
			prometheusConstant.CriticalSeverity,
			"",
		),
	)
	o.Observer.Poll(t.Context())
	o.Alertmanager.Remove("abc123")
	fresh := o.Restart()
	fresh.Observer.Poll(t.Context())
	assert.Integer(t, 0, fresh.Firing())
	records := fresh.Alerts("HighMemory")
	assert.Count(t, 1, records)
	assert.NotNil(t, records[0].End)
}

func TestPollPrunesOldRecords(t *testing.T) {
	o := observer_tester.New(t, service_tester.WithRetention(0))
	o.Alertmanager.Add(
		alert.NewBasic(
			"abc123",
			"HighMemory",
			prometheusConstant.CriticalSeverity,
			"",
		),
	)
	o.Observer.Poll(t.Context())
	o.Alertmanager.Remove("abc123")
	o.Observer.Poll(t.Context())
	assert.Count(t, 0, o.Alerts("HighMemory"))
}

func TestPollTracksLastPollTime(t *testing.T) {
	o := observer_tester.New(t)
	assert.True(t, o.Service.LastPoll().IsZero())
	o.Observer.Poll(t.Context())
	assert.False(t, o.Service.LastPoll().IsZero())
}

func TestPollSetsGauges(t *testing.T) {
	o := observer_tester.New(t)
	o.Alertmanager.Add(
		alert.NewBasic(
			"abc123",
			"HighMemory",
			prometheusConstant.CriticalSeverity,
			"",
		),
	)
	o.Alertmanager.Add(
		alert.NewBasic(
			"def456",
			"DiskFull",
			prometheusConstant.WarningSeverity,
			"",
		),
	)
	o.Observer.Poll(t.Context())
	assert.Float(t, 2, o.Gauge(constant.FiringMetric))
	assert.Float(t, 2, o.Gauge(constant.RecordsMetric))
	assert.True(t, o.Gauge(constant.LastPollMetric) > 0)
}
