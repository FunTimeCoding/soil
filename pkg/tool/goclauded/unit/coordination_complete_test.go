package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/constant"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/unit/base"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/unit/delivery_tester"
	"testing"
)

func TestCompleteToolReachesSessionActivity(t *testing.T) {
	s := base.New(t)
	a := s.NewSession()
	a.Announce("building search index")
	a.CheckLive()
	a.Client.MustCallTool(
		constant.Complete,
		map[string]any{constant.Message: "search index and refresh implemented"},
	)
	r := a.CheckLive()
	completions := delivery_tester.ClientKindEntries(
		r.Entries,
		constant.QueueSessionComplete,
	)
	assert.True(t, len(completions) > 0)
	assert.StringContains(t, "building search index", completions[0].Body)
}

func TestCompleteHistoryEvent(t *testing.T) {
	s := base.New(t)
	a := s.NewSession()
	a.Announce("reviewing proposals")
	a.Client.MustCallTool(
		constant.Complete,
		map[string]any{
			constant.Message: "reviewed 8 proposals into design docs",
		},
	)
	history := a.Client.MustCallTool(constant.History, map[string]any{})
	assert.StringContains(t, "completed reviewing proposals", history)
	assert.StringContains(t, "reviewed 8 proposals into design docs", history)
}

func TestCompleteAndReannounce(t *testing.T) {
	s := base.New(t)
	a := s.NewSession()
	a.Announce("first task")
	a.CheckLive()
	a.Client.MustCallTool(
		constant.Complete,
		map[string]any{constant.Message: "done with first"},
	)
	a.Announce("second task")
	r := a.CheckLive()
	announces := delivery_tester.ClientKindEntries(
		r.Entries,
		constant.QueueSessionAnnounce,
	)
	assert.True(t, len(announces) > 0)
	assert.StringContains(t, "second task", announces[len(announces)-1].Body)
}

func TestCompleteWithExplicitTopic(t *testing.T) {
	s := base.New(t)
	a := s.NewSession()
	a.Announce("main work")
	a.Client.MustCallTool(
		constant.Complete,
		map[string]any{constant.Message: "main work done"},
	)
	a.Client.MustCallTool(
		constant.Complete,
		map[string]any{
			constant.Topic:   "ad-hoc fix",
			constant.Message: "fixed the spacing bug",
		},
	)
	history := a.Client.MustCallTool(constant.History, map[string]any{})
	assert.StringContains(t, "completed ad-hoc fix", history)
	assert.StringContains(t, "fixed the spacing bug", history)
}

func TestCompleteNoTopicNoAnnounce(t *testing.T) {
	s := base.New(t)
	a := s.NewSession()
	a.Announce("work")
	a.Client.MustCallTool(
		constant.Complete,
		map[string]any{constant.Message: "done"},
	)
	result := a.Client.MustCallToolError(
		constant.Complete,
		map[string]any{constant.Message: "nothing to complete"},
	)
	assert.StringContains(t, "no active topic", result)
}

func TestCompleteBeforeAnnounce(t *testing.T) {
	s := base.New(t)
	a := s.NewSession()
	result := a.Client.MustCallToolError(
		constant.Complete,
		map[string]any{constant.Message: "nothing to complete"},
	)
	assert.StringContains(t, "announce first", result)
}
