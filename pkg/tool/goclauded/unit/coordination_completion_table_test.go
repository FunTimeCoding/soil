package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/constant"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/unit/base"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/unit/delivery_tester"
	"testing"
)

func TestCompletionTableAfterComplete(t *testing.T) {
	s := base.New(t)
	a := s.NewSession()
	a.Announce("search index")
	a.Client.MustCallTool(
		constant.Complete,
		map[string]any{constant.Message: "search index implemented"},
	)
	c := s.Store.RecentCompletions()
	assert.Count(t, 1, c)
	assert.String(t, a.Name(), c[0].Name)
	assert.String(t, "complete", c[0].Kind)
	assert.String(t, "search index", c[0].Topic)
	assert.String(t, "search index implemented", c[0].Summary)
	assert.False(t, c[0].CompleteTime.IsZero())
}

func TestCompletionTableAfterUpdate(t *testing.T) {
	s := base.New(t)
	a := s.NewSession()
	a.Announce("initial")
	a.Client.MustCallTool(
		constant.Update,
		map[string]any{
			constant.Message: "completed",
			constant.Topic:   "milestone reached",
		},
	)
	c := s.Store.RecentCompletions()
	assert.Count(t, 1, c)
	assert.String(t, a.Name(), c[0].Name)
	assert.String(t, "update", c[0].Kind)
	assert.String(t, "milestone reached", c[0].Topic)
	assert.String(t, "completed", c[0].Summary)
	assert.False(t, c[0].CompleteTime.IsZero())
}

func TestCompletionTableHookContext(t *testing.T) {
	s := base.New(t)
	a := s.NewSession()
	b := s.NewSession()
	a.Announce("search index")
	b.CheckLive()
	a.Client.MustCallTool(
		constant.Complete,
		map[string]any{constant.Message: "done"},
	)
	a.Announce("next task")
	a.Client.MustCallTool(
		constant.Update,
		map[string]any{
			constant.Message: "completed",
			constant.Topic:   "pivot to testing",
		},
	)
	r := b.CheckLive()
	assert.True(t, r.Changed)
	completions := delivery_tester.ClientKindEntries(
		r.Entries,
		constant.QueueSessionComplete,
	)
	updates := delivery_tester.ClientKindEntries(
		r.Entries,
		constant.QueueSessionUpdate,
	)
	assert.True(t, len(completions) > 0)
	assert.True(t, len(updates) > 0)
}
