package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/constant"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/unit/base"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/unit/label_tester"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/unit/target_tester"
	"testing"
)

func TestRecentSessionsCarriesLabels(t *testing.T) {
	s := base.New(t)
	a := s.NewSession()
	a.Announce("working")
	a.CheckLive()
	set, e := a.GeneratedClient.PostSessionLabelWithResponse(
		a.Context,
		a.UUID,
		label_tester.Body("environment", "staging", "reconciler"),
	)
	assert.FatalOnError(t, e)
	assert.Integer(t, 200, set.StatusCode())
	targets, f := s.Client().RecentSessions(t.Context(), 25)
	assert.FatalOnError(t, f)
	assert.True(t, len(targets) > 0)
	found := target_tester.Find(targets, a.UUID)
	assert.FatalNotNil(t, found)
	assert.Any(t, []string{"staging"}, found.Labels["environment"])
}

func TestRecentSessionsCarriesEveryValueOfKey(t *testing.T) {
	s := base.New(t)
	a := s.NewSession()
	a.Announce("working")
	a.CheckLive()
	c := s.Client()
	assert.FatalOnError(
		t,
		c.SetLabel(
			t.Context(),
			a.UUID,
			constant.FixtureLabelKey,
			"on_call,lead",
			"reconciler",
		),
	)
	targets, e := c.RecentSessions(t.Context(), 25)
	assert.FatalOnError(t, e)
	found := target_tester.Find(targets, a.UUID)
	assert.FatalNotNil(t, found)
	assert.Any(
		t,
		[]string{"lead", "on_call"},
		found.Labels[constant.FixtureLabelKey],
	)
	assert.True(t, found.Holds(constant.FixtureLabelKey, "LEAD"))
}

func TestRecentSessionsCarriesActivityTime(t *testing.T) {
	s := base.New(t)
	a := s.NewSession()
	a.Announce("working")
	a.CheckLive()
	targets, e := s.Client().RecentSessions(t.Context(), 25)
	assert.FatalOnError(t, e)
	found := target_tester.Find(targets, a.UUID)
	assert.FatalNotNil(t, found)
	assert.False(t, found.LastSeen.IsZero())
}

func TestRecentSessionsKeepsUnlabelledSessions(t *testing.T) {
	s := base.New(t)
	a := s.NewSession()
	a.Announce("working")
	a.CheckLive()
	targets, e := s.Client().RecentSessions(t.Context(), 25)
	assert.FatalOnError(t, e)
	found := target_tester.Find(targets, a.UUID)
	assert.FatalNotNil(t, found)
	assert.Integer(t, 0, len(found.Labels))
}
