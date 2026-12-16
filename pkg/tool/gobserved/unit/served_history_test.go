package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/generated/client"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/unit/alert_tester"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/unit/base"
	"testing"
)

func TestServedHistoryRecordsOverviewRead(t *testing.T) {
	s := base.New(
		t,
		base.WithoutGrafana(),
		base.WithAlert(alert_tester.WithInstances("alfa")),
	)
	s.Alert.Alfa().Alertmanager.Add(
		alert_tester.FiringAlert("bravo", "Charlie", nil),
	)
	s.ReadAlertmanagers()
	v, e := s.DaemonClient().GetHistoryRecent(
		t.Context(),
		&client.GetHistoryRecentParams{},
	)
	assert.FatalOnError(t, e)
	assert.Count(t, 1, v)
	assert.String(t, "alfa", v[0].Instance)
	assert.String(t, "bravo", v[0].Fingerprint)
	assert.String(t, "Charlie", v[0].Name)
	assert.String(t, "firing", string(v[0].Status))
}

func TestServedHistoryCursorWalksForward(t *testing.T) {
	s := base.New(
		t,
		base.WithoutGrafana(),
		base.WithAlert(alert_tester.WithInstances("alfa")),
	)
	s.Alert.Alfa().Alertmanager.Add(
		alert_tester.FiringAlert("bravo", "Charlie", nil),
	)
	s.Alert.Alfa().Alertmanager.Add(
		alert_tester.FiringAlert("delta", "Echo", nil),
	)
	s.ReadAlertmanagers()
	c := s.DaemonClient()
	status, e := c.GetHistoryStatus(t.Context())
	assert.FatalOnError(t, e)
	assert.Integer(t, 2, status.LatestIdentifier)
	assert.Integer(t, 2, status.TotalRecords)
	assert.NotNil(t, status.LastPoll)
	first, f := c.GetHistory(
		t.Context(),
		&client.GetHistoryParams{After: new(0), Limit: new(1)},
	)
	assert.FatalOnError(t, f)
	assert.Count(t, 1, first)
	assert.Integer(t, 1, first[0].Identifier)
	rest, g := c.GetHistory(
		t.Context(),
		&client.GetHistoryParams{After: &first[0].Identifier},
	)
	assert.FatalOnError(t, g)
	assert.Count(t, 1, rest)
	assert.Integer(t, 2, rest[0].Identifier)
}

func TestServedHistoryFeedFollowsNextLink(t *testing.T) {
	s := base.New(
		t,
		base.WithoutGrafana(),
		base.WithAlert(alert_tester.WithInstances("alfa")),
	)
	s.Alert.Alfa().Alertmanager.Add(
		alert_tester.FiringAlert("bravo", "Charlie", nil),
	)
	s.Alert.Alfa().Alertmanager.Add(
		alert_tester.FiringAlert("delta", "Echo", nil),
	)
	s.ReadAlertmanagers()
	c := s.DaemonClient()
	first, e := c.HistoryFeed(t.Context(), 0, 1)
	assert.FatalOnError(t, e)
	assert.Count(t, 1, first.Records)
	assert.Integer(t, 1, int(first.Next))
	assert.True(t, first.More)
	last, f := c.HistoryFeed(t.Context(), first.Next, 1)
	assert.FatalOnError(t, f)
	assert.Count(t, 1, last.Records)
	assert.Integer(t, 2, int(last.Next))
	assert.False(t, last.More)
}

func TestServedHistoryResolvesGoneAlert(t *testing.T) {
	s := base.New(
		t,
		base.WithoutGrafana(),
		base.WithAlert(alert_tester.WithInstances("alfa")),
	)
	s.Alert.Alfa().Alertmanager.Add(
		alert_tester.FiringAlert("bravo", "Charlie", nil),
	)
	s.ReadAlertmanagers()
	s.Alert.Alfa().Alertmanager.Remove("bravo")
	s.ReadAlertmanagers()
	v, e := s.DaemonClient().GetHistory(
		t.Context(),
		&client.GetHistoryParams{Name: new("Charlie")},
	)
	assert.FatalOnError(t, e)
	assert.Count(t, 1, v)
	assert.String(t, "resolved", string(v[0].Status))
	assert.NotNil(t, v[0].End)
}

func TestServedHistoryByIdentifierSkipsUnknown(t *testing.T) {
	s := base.New(
		t,
		base.WithoutGrafana(),
		base.WithAlert(alert_tester.WithInstances("alfa")),
	)
	s.Alert.Alfa().Alertmanager.Add(
		alert_tester.FiringAlert("bravo", "Charlie", nil),
	)
	s.ReadAlertmanagers()
	v, e := s.DaemonClient().GetHistory(
		t.Context(),
		&client.GetHistoryParams{Identifier: new([]int{1, 99})},
	)
	assert.FatalOnError(t, e)
	assert.Count(t, 1, v)
	assert.Integer(t, 1, v[0].Identifier)
}

func TestServedHistoryRefusesTwoSelectors(t *testing.T) {
	s := base.New(t, base.WithoutGrafana())
	_, e := s.DaemonClient().GetHistory(
		t.Context(),
		&client.GetHistoryParams{Name: new("Charlie"), After: new(0)},
	)
	assert.StringContains(
		t,
		"exactly one of name, after or identifier",
		e.Error(),
	)
}

func TestServedHistoryTopCountsByName(t *testing.T) {
	s := base.New(
		t,
		base.WithoutGrafana(),
		base.WithAlert(alert_tester.WithInstances("alfa")),
	)
	s.Alert.Alfa().Alertmanager.Add(
		alert_tester.FiringAlert("bravo", "Charlie", nil),
	)
	s.Alert.Alfa().Alertmanager.Add(
		alert_tester.FiringAlert("delta", "Charlie", nil),
	)
	s.ReadAlertmanagers()
	v, e := s.DaemonClient().GetHistoryTop(
		t.Context(),
		&client.GetHistoryTopParams{},
	)
	assert.FatalOnError(t, e)
	assert.Count(t, 1, v)
	assert.String(t, "Charlie", v[0].Name)
	assert.Integer(t, 2, v[0].Count)
	assert.Integer(t, 2, v[0].CurrentlyFiring)
}

func TestServedHistoryStatusBeforeAnyRead(t *testing.T) {
	s := base.New(
		t,
		base.WithoutGrafana(),
		base.WithAlert(alert_tester.WithInstances("alfa")),
	)
	v, e := s.DaemonClient().GetHistoryStatus(t.Context())
	assert.FatalOnError(t, e)
	assert.Integer(t, 0, v.LatestIdentifier)
	assert.Nil(t, v.LastPoll)
}
