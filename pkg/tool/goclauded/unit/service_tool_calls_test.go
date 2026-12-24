package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/constant"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/store/tool_call"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/unit/service_tester"
	"testing"
	"time"
)

func TestToolCallsRecordModelContextAndBashOnly(t *testing.T) {
	s := service_tester.New(t)
	s.Store.EnsureSession("calls-session")
	s.WriteTranscript("calls-session", "tool-calls.jsonl")
	s.Transcript.EnrichSession(t.Context(), "calls-session")
	fetched, e := s.Transcript.ToolCallsMatching(
		t.Context(),
		"mcp__alfa",
		time.Time{},
	)
	assert.NoError(t, e)
	assert.Count(t, 1, fetched)
	assert.String(t, "calls-session", fetched[0].SessionIdentifier)
	assert.String(t, "call-alfa", fetched[0].CallIdentifier)
	assert.String(t, "mcp__alfa__fetch", fetched[0].Tool)
	assert.String(t, `{"name":"bravo"}`, fetched[0].Input)
	assert.False(t, fetched[0].Failed)
	bash, f := s.Transcript.ToolCallsMatching(t.Context(), "Bash", time.Time{})
	assert.NoError(t, f)
	assert.Count(t, 1, bash)
	assert.True(t, bash[0].Failed)
	edits, g := s.Transcript.ToolCallsMatching(t.Context(), "Edit", time.Time{})
	assert.NoError(t, g)
	assert.Count(t, 0, edits)
	reads, h := s.Transcript.ToolCallsMatching(
		t.Context(),
		constant.ReadTool,
		time.Time{},
	)
	assert.NoError(t, h)
	assert.Count(t, 0, reads)
}

func TestToolCallsReplayOnceAndWindow(t *testing.T) {
	s := service_tester.New(t)
	s.Store.EnsureSession("replay-session")
	assert.NoError(
		t,
		s.Store.Store.SaveToolCalls(
			t.Context(),
			[]*tool_call.Call{
				tool_call.New(
					"replay-session",
					"call-bash",
					"Bash",
					"{}",
					true,
					time.Date(2026, 5, 26, 11, 0, 5, 0, time.UTC),
				),
			},
		),
	)
	s.WriteTranscript("replay-session", "tool-calls.jsonl")
	s.Transcript.EnrichSession(t.Context(), "replay-session")
	_, e := s.Transcript.ColdBackfillAllSessions(t.Context())
	assert.NoError(t, e)
	bash, f := s.Transcript.ToolCallsMatching(t.Context(), "Bash", time.Time{})
	assert.NoError(t, f)
	assert.Count(t, 1, bash)
	fetched, h := s.Transcript.ToolCallsMatching(
		t.Context(),
		"mcp__alfa",
		time.Time{},
	)
	assert.NoError(t, h)
	assert.Count(t, 1, fetched)
	wildcard, i := s.Transcript.ToolCallsMatching(
		t.Context(),
		"B_sh",
		time.Time{},
	)
	assert.NoError(t, i)
	assert.Count(t, 0, wildcard)
	later, g := s.Transcript.ToolCallsMatching(
		t.Context(),
		"Bash",
		time.Date(2026, 5, 27, 0, 0, 0, 0, time.UTC),
	)
	assert.NoError(t, g)
	assert.Count(t, 0, later)
}

func TestToolCallsGoWithTheirSession(t *testing.T) {
	s := service_tester.New(t)
	s.Store.EnsureSession("gone-session")
	s.WriteTranscript("gone-session", "tool-calls.jsonl")
	s.Transcript.EnrichSession(t.Context(), "gone-session")
	assert.NoError(t, s.Store.Store.DeleteSession(t.Context(), "gone-session"))
	left, e := s.Transcript.ToolCallsMatching(t.Context(), "Bash", time.Time{})
	assert.NoError(t, e)
	assert.Count(t, 0, left)
}
