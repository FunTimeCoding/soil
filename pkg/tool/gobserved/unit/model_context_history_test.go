package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/notation"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/constant"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/convert/history_convert"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/generated/server"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/unit/alert_tester"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/unit/base"
	"testing"
)

func TestAlertHistoryToolAnswersRecentWindow(t *testing.T) {
	s := base.New(
		t,
		base.WithSkipGrafana(),
		base.WithAlert(alert_tester.WithInstances("alfa")),
	)
	s.Alert.Alfa().Alertmanager.Add(
		alert_tester.FiringAlert("bravo", "Charlie", nil),
	)
	s.ReadAlertmanagers()
	var v history_convert.RecordPage
	notation.MustDecodeBytes(
		[]byte(s.Tools().MustCallTool(constant.AlertHistory, nil)),
		&v,
		false,
	)
	assert.Integer(t, 1, v.Total)
	assert.String(t, "alfa", v.Records[0].Instance)
	assert.String(t, "Charlie", v.Records[0].Name)
}

func TestAlertHistoryToolNarrowsToName(t *testing.T) {
	s := base.New(
		t,
		base.WithSkipGrafana(),
		base.WithAlert(alert_tester.WithInstances("alfa")),
	)
	s.Alert.Alfa().Alertmanager.Add(
		alert_tester.FiringAlert("bravo", "Charlie", nil),
	)
	s.Alert.Alfa().Alertmanager.Add(
		alert_tester.FiringAlert("delta", "Echo", nil),
	)
	s.ReadAlertmanagers()
	var v history_convert.RecordPage
	notation.MustDecodeBytes(
		[]byte(
			s.Tools().MustCallTool(
				constant.AlertHistory,
				map[string]any{"name": "Echo"},
			),
		),
		&v,
		false,
	)
	assert.Integer(t, 1, v.Total)
	assert.String(t, "delta", v.Records[0].Fingerprint)
}

func TestAlertHistoryToolNameWithinWindow(t *testing.T) {
	s := base.New(
		t,
		base.WithSkipGrafana(),
		base.WithAlert(alert_tester.WithInstances("alfa")),
	)
	s.Alert.Alfa().Alertmanager.Add(
		alert_tester.FiringAlert("bravo", "Charlie", nil),
	)
	s.ReadAlertmanagers()
	var v history_convert.RecordPage
	notation.MustDecodeBytes(
		[]byte(
			s.Tools().MustCallTool(
				constant.AlertHistory,
				map[string]any{
					"name":  "Charlie",
					"start": "2099-01-01T00:00:00Z",
				},
			),
		),
		&v,
		false,
	)
	assert.Integer(t, 0, v.Total)
}

func TestAlertHistoryToolPages(t *testing.T) {
	s := base.New(
		t,
		base.WithSkipGrafana(),
		base.WithAlert(alert_tester.WithInstances("alfa")),
	)

	for _, f := range []string{"bravo", "delta", "foxtrot"} {
		s.Alert.Alfa().Alertmanager.Add(
			alert_tester.FiringAlert(f, "Charlie", nil),
		)
	}

	s.ReadAlertmanagers()
	var v history_convert.RecordPage
	notation.MustDecodeBytes(
		[]byte(
			s.Tools().MustCallTool(
				constant.AlertHistory,
				map[string]any{"limit": 2, "offset": 1},
			),
		),
		&v,
		false,
	)
	assert.Integer(t, 3, v.Total)
	assert.Count(t, 2, v.Records)
}

func TestAlertHistoryToolRefusesInvalidStart(t *testing.T) {
	s := base.New(
		t,
		base.WithSkipGrafana(),
		base.WithAlert(alert_tester.WithInstances("alfa")),
	)
	assert.StringContains(
		t,
		"start is not RFC3339",
		s.Tools().MustCallToolError(
			constant.AlertHistory,
			map[string]any{"start": "yesterday"},
		),
	)
}

func TestTopAlertsToolCountsByName(t *testing.T) {
	s := base.New(
		t,
		base.WithSkipGrafana(),
		base.WithAlert(alert_tester.WithInstances("alfa")),
	)
	s.Alert.Alfa().Alertmanager.Add(
		alert_tester.FiringAlert("bravo", "Charlie", nil),
	)
	s.Alert.Alfa().Alertmanager.Add(
		alert_tester.FiringAlert("delta", "Charlie", nil),
	)
	s.Alert.Alfa().Alertmanager.Add(
		alert_tester.FiringAlert("foxtrot", "Golf", nil),
	)
	s.ReadAlertmanagers()
	var v []server.HistoryTop
	notation.MustDecodeBytes(
		[]byte(
			s.Tools().MustCallTool(
				constant.TopAlerts,
				map[string]any{"count": 1},
			),
		),
		&v,
		false,
	)
	assert.Count(t, 1, v)
	assert.String(t, "Charlie", v[0].Name)
	assert.Integer(t, 2, v[0].Count)
}
