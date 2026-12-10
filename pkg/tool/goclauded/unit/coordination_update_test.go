package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/constant"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/unit/base"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/unit/delivery_tester"
	"testing"
)

func TestUpdateToolReachesSessionActivity(t *testing.T) {
	s := base.New(t)
	a := s.NewSession()
	a.Announce("first topic")
	a.CheckLive()
	a.Client.MustCallTool(
		constant.Update,
		map[string]any{
			constant.Message: "completed",
			constant.Topic:   "second topic",
		},
	)
	r := a.CheckLive()
	updates := delivery_tester.ClientKindEntries(
		r.Entries,
		constant.QueueSessionUpdate,
	)
	assert.True(t, len(updates) > 0)
	assert.StringContains(t, "second topic", updates[0].Body)
}

func TestUpdateMultiple(t *testing.T) {
	s := base.New(t)
	a := s.NewSession()
	a.Announce("step one")
	a.CheckLive()
	a.Client.MustCallTool(
		constant.Update,
		map[string]any{
			constant.Message: "completed",
			constant.Topic:   "step two",
		},
	)
	a.Client.MustCallTool(
		constant.Update,
		map[string]any{
			constant.Message: "completed",
			constant.Topic:   "step three",
		},
	)
	r := a.CheckLive()
	updates := delivery_tester.ClientKindEntries(
		r.Entries,
		constant.QueueSessionUpdate,
	)
	assert.True(t, len(updates) >= 2)
}

func TestUpdateHistoryEvents(t *testing.T) {
	s := base.New(t)
	a := s.NewSession()
	a.Announce("initial")
	a.Client.MustCallTool(
		constant.Update,
		map[string]any{
			constant.Message: "completed",
			constant.Topic:   "milestone one",
		},
	)
	r := a.Client.MustCallTool(constant.History, map[string]any{})
	assert.StringContains(t, "updated milestone one: completed", r)
}

func TestUpdateWithoutHeaderUnknown(t *testing.T) {
	s := base.New(t)
	assert.StringContains(
		t,
		"sent no X-Claude-Session",
		s.ContextServer.Connect(t).MustCallToolError(
			constant.Update,
			map[string]any{
				constant.Message: "completed",
				constant.Topic:   "premature update",
			},
		),
	)
}
