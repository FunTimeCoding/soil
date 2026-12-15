package unit

import (
	"fmt"
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/errors/unexpected"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/client/mock_client"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/generated/client"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/unit/alert_tester"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/unit/base"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/unit/history_tester"
	"testing"
	"time"
)

func TestHistoryDoubleAnswersWhatServerAnswers(t *testing.T) {
	s := base.New(
		t,
		base.WithoutGrafana(),
		base.WithAlert(alert_tester.WithInstances("alfa")),
	)

	for i := 1; i <= 30; i++ {
		s.Alert.Alfa().Alertmanager.Add(
			alert_tester.FiringAlert(
				fmt.Sprintf("fingerprint%d", i),
				fmt.Sprintf("Alert%d", i),
				nil,
			),
		)
	}

	s.ReadAlertmanagers()
	s.Alert.Alfa().Alertmanager.Remove("fingerprint1")
	s.ReadAlertmanagers()
	c := s.DaemonClient()
	m := history_tester.Mirror(t, c)
	served, e := c.GetHistoryStatus(t.Context())
	assert.FatalOnError(t, e)
	mocked, f := m.GetHistoryStatus(t.Context())
	assert.FatalOnError(t, f)
	assert.Integer(t, 30, served.LatestIdentifier)
	assert.Integer(t, served.LatestIdentifier, mocked.LatestIdentifier)
	assert.Integer(t, served.TotalRecords, mocked.TotalRecords)

	for _, p := range []*client.GetHistoryAfterParams{
		{Identifier: 0},
		{Identifier: 0, Limit: new(1)},
		{Identifier: 0, Limit: new(100)},
		{Identifier: 0, Limit: new(0)},
		{Identifier: 0, Limit: new(-3)},
		{Identifier: 10, Limit: new(25)},
		{Identifier: -5},
		{Identifier: 30},
	} {
		want, g := c.GetHistoryAfter(t.Context(), p)
		assert.FatalOnError(t, g)
		got, h := m.GetHistoryAfter(t.Context(), p)
		assert.FatalOnError(t, h)
		assert.String(
			t,
			history_tester.RecordLines(want),
			history_tester.RecordLines(got),
		)
	}

	var all []int

	for i := 1; i <= 30; i++ {
		all = append(all, i)
	}

	for _, p := range []*client.GetHistoryByIdentifierParams{
		{Identifier: []int{1, 2}},
		{Identifier: []int{0, -1, 2}},
		{Identifier: all},
		{Identifier: []int{999}},
	} {
		want, g := c.GetHistoryByIdentifier(t.Context(), p)
		assert.FatalOnError(t, g)
		got, h := m.GetHistoryByIdentifier(t.Context(), p)
		assert.FatalOnError(t, h)
		assert.String(
			t,
			history_tester.RecordLines(want),
			history_tester.RecordLines(got),
		)
	}
}

func TestHistoryDoubleFailsOneMethodByItsValue(t *testing.T) {
	m := mock_client.New()
	m.SeedHistory("alfa", "Bravo", nil, time.Now())
	m.Fail(m.GetHistoryAfter, unexpected.Format("page refused"))
	_, e := m.GetHistoryAfter(t.Context(), &client.GetHistoryAfterParams{})
	assert.StringContains(t, "page refused", e.Error())
	status, f := m.GetHistoryStatus(t.Context())
	assert.FatalOnError(t, f)
	assert.Integer(t, 1, status.LatestIdentifier)
	v, g := m.GetHistoryByIdentifier(
		t.Context(),
		&client.GetHistoryByIdentifierParams{Identifier: []int{1}},
	)
	assert.FatalOnError(t, g)
	assert.Count(t, 1, v)
}
