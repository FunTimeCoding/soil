package unit

import (
	"errors"
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/event/mock_notifier"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/unit/alert_tester"
	"testing"
)

func TestOverviewRecordsFiringAlertUnderItsInstance(t *testing.T) {
	a := alert_tester.New(t)
	a.Alfa().Alertmanager.Add(alert_tester.FiringAlert("alfa", "Bravo", nil))
	s := a.Overview(mock_notifier.New(), "alfa")
	assert.Count(t, 0, s.Refresh(t.Context()))
	open, e := a.Records().UnresolvedFingerprints(t.Context(), "alfa")
	assert.NoError(t, e)
	assert.Strings(t, []string{"alfa"}, open)
}

func TestOverviewClosesRecordOfGoneAlert(t *testing.T) {
	a := alert_tester.New(t)
	a.Alfa().Alertmanager.Add(alert_tester.FiringAlert("alfa", "Bravo", nil))
	s := a.Overview(mock_notifier.New(), "alfa")
	assert.Count(t, 0, s.Refresh(t.Context()))
	a.Alfa().Alertmanager.Remove("alfa")
	assert.Count(t, 0, s.Refresh(t.Context()))
	open, e := a.Records().UnresolvedFingerprints(t.Context(), "alfa")
	assert.NoError(t, e)
	assert.Count(t, 0, open)
}

func TestOverviewOutageClosesNoRecord(t *testing.T) {
	a := alert_tester.New(t)
	a.Alfa().Alertmanager.Add(alert_tester.FiringAlert("alfa", "Bravo", nil))
	s := a.Overview(mock_notifier.New(), "alfa")
	assert.Count(t, 0, s.Refresh(t.Context()))
	a.Alfa().Alertmanager.Fail(errors.New("alertmanager refused"))
	assert.Count(t, 1, s.Refresh(t.Context()))
	open, e := a.Records().UnresolvedFingerprints(t.Context(), "alfa")
	assert.NoError(t, e)
	assert.Strings(t, []string{"alfa"}, open)
}
