package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/constant"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/types/event_query"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/unit/base"
	"testing"
)

func TestEdit(t *testing.T) {
	s := base.New(t)
	a := s.NewSession()
	a.Announce("some work")
	a.Client.MustCallTool(
		constant.Complete,
		map[string]any{constant.Message: "hasty summary"},
	)
	events := s.Store.Events(event_query.New().SetLimit(1))
	assert.Count(t, 1, events)
	a.Client.MustCallTool(
		constant.EditEvent,
		map[string]any{
			constant.Identifier: float64(events[0].Identifier),
			constant.Message:    "corrected summary with design details",
		},
	)
	assert.StringContains(
		t,
		"corrected summary with design details",
		a.Client.MustCallTool(constant.History, map[string]any{}),
	)
}

func TestEditNegativeIdentifier(t *testing.T) {
	s := base.New(t)
	a := s.NewSession()
	a.Announce("bind identity")
	assert.StringContains(
		t,
		"invalid event identifier",
		a.Client.MustCallToolError(
			constant.EditEvent,
			map[string]any{
				constant.Identifier: float64(-1),
				constant.Message:    "should fail",
			},
		),
	)
}
