package unit

import (
	"context"
	"errors"
	"github.com/funtimecoding/soil/pkg/assert"
	soilErrors "github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"github.com/funtimecoding/soil/pkg/prometheus/loki/message"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/unit/alert_tester"
	"testing"
	"time"
)

func TestAlertLogsPodEventsAndLines(t *testing.T) {
	a := alert_tester.New(t)
	s := a.LabelledOverview(
		map[string]string{"namespace": "delta", "pod": "echo"},
	)
	a.Alfa().Loki.Answer(
		`{job="loki.source.kubernetes_events", kind="Pod", name="echo", namespace="delta"}`,
		message.NewDecoded(
			alert_tester.ChartNow(),
			map[string]string{
				"reason":   "FailedScheduling",
				"severity": "Warning",
			},
			`name=echo kind=Pod reason=FailedScheduling type=Warning msg="0/3 nodes are available" objectRV=1`,
			nil,
		),
	)
	a.Alfa().Loki.Answer(
		`{namespace="delta", pod="echo"}`,
		message.NewDecoded(alert_tester.ChartNow(), nil, "plain foxtrot", nil),
	)
	l, e := s.AlertLogs(t.Context(), "alfa", alert_tester.ChartNow())
	assert.FatalOnError(t, e)
	assert.True(t, l.Named)
	assert.True(t, l.Pod)
	assert.Count(t, 1, l.Events)
	assert.String(t, "0/3 nodes are available", l.Events[0].Text)
	assert.String(t, "Warning", l.Events[0].Severity)
	assert.Count(t, 1, l.Lines)
	assert.String(t, "plain foxtrot", l.Lines[0].Text)
	assert.String(t, "", l.Lines[0].Level)
}

func TestAlertLogsContainerNarrowsLines(t *testing.T) {
	a := alert_tester.New(t)
	s := a.LabelledOverview(
		map[string]string{
			"namespace": "delta",
			"pod":       "echo",
			"container": "golf",
		},
	)
	_, e := s.AlertLogs(t.Context(), "alfa", alert_tester.ChartNow())
	assert.FatalOnError(t, e)
	assert.Strings(
		t,
		[]string{
			`{job="loki.source.kubernetes_events", kind="Pod", name="echo", namespace="delta"}`,
			`{namespace="delta", pod="echo", container="golf"}`,
		},
		a.Alfa().Loki.Asked,
	)
}

func TestAlertLogsDeploymentEventsWithoutLines(t *testing.T) {
	a := alert_tester.New(t)
	s := a.LabelledOverview(
		map[string]string{"namespace": "delta", "deployment": "hotel"},
	)
	l, e := s.AlertLogs(t.Context(), "alfa", alert_tester.ChartNow())
	assert.FatalOnError(t, e)
	assert.True(t, l.Named)
	assert.False(t, l.Pod)
	assert.Strings(
		t,
		[]string{
			`{job="loki.source.kubernetes_events", kind="Deployment", name="hotel", namespace="delta"}`,
		},
		a.Alfa().Loki.Asked,
	)
}

func TestAlertLogsNodeEventsWithoutNamespace(t *testing.T) {
	a := alert_tester.New(t)
	s := a.LabelledOverview(map[string]string{"node": "india"})
	_, e := s.AlertLogs(t.Context(), "alfa", alert_tester.ChartNow())
	assert.FatalOnError(t, e)
	assert.Strings(
		t,
		[]string{
			`{job="loki.source.kubernetes_events", kind="Node", name="india"}`,
		},
		a.Alfa().Loki.Asked,
	)
}

func TestAlertLogsUnnamedAsksNothing(t *testing.T) {
	a := alert_tester.New(t)
	s := a.LabelledOverview(map[string]string{"instance": "juliett:9100"})
	l, e := s.AlertLogs(t.Context(), "alfa", alert_tester.ChartNow())
	assert.FatalOnError(t, e)
	assert.False(t, l.Named)
	assert.False(t, l.Pod)
	assert.Count(t, 0, a.Alfa().Loki.Asked)
}

func TestAlertLogsRepeatedEventsFolded(t *testing.T) {
	a := alert_tester.New(t)
	s := a.LabelledOverview(
		map[string]string{"namespace": "delta", "pod": "echo"},
	)
	labels := map[string]string{
		"reason":   "FailedScheduling",
		"severity": "Warning",
	}
	a.Alfa().Loki.Answer(
		`{job="loki.source.kubernetes_events", kind="Pod", name="echo", namespace="delta"}`,
		message.NewDecoded(
			alert_tester.ChartNow(),
			labels,
			`name=echo kind=Pod reason=FailedScheduling type=Warning msg="0/3 nodes are available" objectRV=1`,
			nil,
		),
		message.NewDecoded(
			alert_tester.ChartNow(),
			labels,
			`reason=FailedScheduling msg="0/3 nodes are available" objectRV=2`,
			nil,
		),
		message.NewDecoded(
			alert_tester.ChartNow(),
			map[string]string{"reason": "BackOff"},
			`reason=BackOff msg="kilo"`,
			nil,
		),
	)
	l, e := s.AlertLogs(t.Context(), "alfa", alert_tester.ChartNow())
	assert.FatalOnError(t, e)
	assert.Count(t, 2, l.Events)
	assert.Integer(t, 2, l.Events[0].Count)
	assert.Integer(t, 1, l.Events[1].Count)
}

func TestAlertLogsCapped(t *testing.T) {
	a := alert_tester.New(t)
	s := a.LabelledOverview(
		map[string]string{"namespace": "delta", "pod": "echo"},
	)
	_, e := s.AlertLogs(t.Context(), "alfa", alert_tester.ChartNow())
	assert.FatalOnError(t, e)
	assert.Integers(t, []int{20, 40}, a.Alfa().Loki.Limits)
}

func TestAlertLogsStructuredLevelRead(t *testing.T) {
	a := alert_tester.New(t)
	s := a.LabelledOverview(
		map[string]string{"namespace": "delta", "pod": "echo"},
	)
	a.Alfa().Loki.Answer(
		`{namespace="delta", pod="echo"}`,
		message.NewDecoded(
			alert_tester.ChartNow(),
			nil,
			`{"level":"ERROR","msg":"lima"}`,
			map[string]any{"level": "ERROR", "msg": "lima"},
		),
	)
	l, e := s.AlertLogs(t.Context(), "alfa", alert_tester.ChartNow())
	assert.FatalOnError(t, e)
	assert.Count(t, 1, l.Lines)
	assert.String(t, "ERROR", l.Lines[0].Level)
	assert.String(t, "lima", l.Lines[0].Text)
}

func TestAlertLogsUnknownAlertNotFound(t *testing.T) {
	a := alert_tester.New(t)
	s := a.LabelledOverview(
		map[string]string{"namespace": "delta", "pod": "echo"},
	)
	_, e := s.AlertLogs(t.Context(), "missing", alert_tester.ChartNow())
	assert.True(t, not_found.Is(e))
}

func TestAlertLogsLokiFailureAnswered(t *testing.T) {
	a := alert_tester.New(t)
	s := a.LabelledOverview(
		map[string]string{"namespace": "delta", "pod": "echo"},
	)
	a.Alfa().Loki.Failure = errors.New("loki refused")
	_, e := s.AlertLogs(t.Context(), "alfa", alert_tester.ChartNow())
	assert.Error(t, e)
}

func TestAlertLogsNewestFirstAcrossStreams(t *testing.T) {
	a := alert_tester.New(t)
	s := a.LabelledOverview(
		map[string]string{"namespace": "delta", "pod": "echo"},
	)
	older := alert_tester.ChartNow().Add(-5 * time.Minute)
	a.Alfa().Loki.Answer(
		`{job="loki.source.kubernetes_events", kind="Pod", name="echo", namespace="delta"}`,
		message.NewDecoded(
			older,
			map[string]string{"reason": "BackOff"},
			`msg="papa"`,
			nil,
		),
		message.NewDecoded(
			alert_tester.ChartNow().Add(-time.Minute),
			map[string]string{"reason": "Unhealthy"},
			`msg="quebec"`,
			nil,
		),
		message.NewDecoded(
			alert_tester.ChartNow(),
			map[string]string{"reason": "BackOff"},
			`msg="papa"`,
			nil,
		),
	)
	a.Alfa().Loki.Answer(
		`{namespace="delta", pod="echo"}`,
		message.NewDecoded(older, nil, "romeo", nil),
		message.NewDecoded(alert_tester.ChartNow(), nil, "sierra", nil),
	)
	l, e := s.AlertLogs(t.Context(), "alfa", alert_tester.ChartNow())
	assert.FatalOnError(t, e)
	assert.Count(t, 2, l.Events)
	assert.Count(t, 2, l.Lines)
	assert.String(t, "papa", l.Events[0].Text)
	assert.Integer(t, 2, l.Events[0].Count)
	assert.True(t, l.Events[0].At.Equal(alert_tester.ChartNow()))
	assert.String(t, "sierra", l.Lines[0].Text)
}

func TestAlertLogsSameReasonOtherMessageApart(t *testing.T) {
	a := alert_tester.New(t)
	s := a.LabelledOverview(
		map[string]string{"namespace": "delta", "pod": "echo"},
	)
	labels := map[string]string{"reason": "BackOff"}
	a.Alfa().Loki.Answer(
		`{job="loki.source.kubernetes_events", kind="Pod", name="echo", namespace="delta"}`,
		message.NewDecoded(
			alert_tester.ChartNow(),
			labels,
			`msg="Back-off restarting failed container tango"`,
			nil,
		),
		message.NewDecoded(
			alert_tester.ChartNow(),
			labels,
			`msg="Back-off restarting failed container uniform"`,
			nil,
		),
	)
	l, e := s.AlertLogs(t.Context(), "alfa", alert_tester.ChartNow())
	assert.FatalOnError(t, e)
	assert.Count(t, 2, l.Events)
	assert.Integer(t, 1, l.Events[0].Count)
	assert.Integer(t, 1, l.Events[1].Count)
}

func TestInterruptedAlertLogsNeverReadLoki(t *testing.T) {
	a := alert_tester.New(t)
	s := a.LabelledOverview(
		map[string]string{"namespace": "delta", "pod": "echo"},
	)
	a.Alfa().Loki.Answer(
		`{namespace="delta", pod="echo"}`,
		message.NewDecoded(alert_tester.ChartNow(), nil, "plain foxtrot", nil),
	)
	x, cancel := context.WithCancel(t.Context())
	cancel()
	_, e := s.AlertLogs(x, "alfa", alert_tester.ChartNow())
	assert.True(t, soilErrors.Canceled(e))
}
