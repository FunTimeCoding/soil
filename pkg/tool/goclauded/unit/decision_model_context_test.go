package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/constant"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/unit/base"
	"testing"
)

func TestPushedDecisionComesBackDecided(t *testing.T) {
	s := base.New(t)
	c := s.ContextServer.Connect(t)
	c.MustCallTool(
		constant.PushDecision,
		map[string]any{
			constant.SessionParameter:       "alfa",
			constant.PromptParameter:        "which entry rule?",
			constant.DefaultActionParameter: "narrow",
		},
	)
	stored, e := s.Store.Store.Decisions(t.Context(), "alfa")
	assert.NoError(t, e)
	assert.Count(t, 1, stored)
	assert.String(t, "which entry rule?", stored[0].Prompt)
	assert.NoError(
		t,
		s.Store.Store.Decide(
			t.Context(),
			stored[0].Identifier,
			constant.InputKindOther,
			constant.InputChannelQueue,
			"wide",
		),
	)
	assert.StringContains(
		t,
		"which entry rule?",
		c.MustCallTool(
			constant.DecisionStatus,
			map[string]any{constant.SessionParameter: "alfa"},
		),
	)
}
