package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/generative/anthropic/claude/tool_call"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/unit/base"
	"testing"
)

func TestSessionToolsCarryEachCallsInput(t *testing.T) {
	s := base.New(t)
	c := tool_call.New("mcp__alfa__bravo", "toolu_a", "2026-01-02T03:04:05Z")
	c.Input = `{"name":"charlie"}`
	s.Peers.Client.AddToolCall("session-a", c)
	r, e := s.Client().GetSessionTools(t.Context(), "session-a")
	assert.NoError(t, e)
	assert.Count(t, 1, r.Calls)
	assert.FatalNotNil(t, r.Calls[0].Input)
	assert.String(t, `{"name":"charlie"}`, *r.Calls[0].Input)
}
