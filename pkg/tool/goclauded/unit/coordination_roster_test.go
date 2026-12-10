package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/constant"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/unit/base"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/unit/delivery_tester"
	"testing"
)

func TestRosterTwoSessions(t *testing.T) {
	s := base.New(t)
	a := s.NewSession()
	b := s.NewSession()
	a.Announce("search index")
	b.Announce("schema migration")
	roster := a.Client.MustCallTool(constant.Roster, map[string]any{})
	assert.StringContains(t, "search index", roster)
	assert.StringContains(t, "schema migration", roster)
}

func TestRosterAfterRelease(t *testing.T) {
	s := base.New(t)
	a := s.NewSession()
	b := s.NewSession()
	a.Announce("staying")
	b.Announce("leaving")
	b.Client.MustCallTool(constant.Release, map[string]any{})
	r := a.Client.MustCallTool(constant.Roster, map[string]any{})
	assert.StringContains(t, "staying", r)
	assert.StringNotContains(t, "leaving", r)
}

func TestRosterAfterComplete(t *testing.T) {
	s := base.New(t)
	a := s.NewSession()
	a.Announce("some task")
	a.CheckLive()
	a.Client.MustCallTool(
		constant.Complete,
		map[string]any{constant.Message: "done"},
	)
	r := a.CheckLive()
	completions := delivery_tester.ClientKindEntries(
		r.Entries,
		constant.QueueSessionComplete,
	)
	assert.True(t, len(completions) > 0)
}
