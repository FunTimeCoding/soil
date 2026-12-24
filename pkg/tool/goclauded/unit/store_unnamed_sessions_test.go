package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/unit/store_tester"
	"testing"
)

func TestUnnamedSessionsFilterAndOrder(t *testing.T) {
	s := store_tester.New(t)
	s.EnsureSession("session-1")
	s.EnsureSession("session-2")
	s.EnsureSession("session-3")
	assert.NoError(
		t,
		s.Store.UpdateFields(
			t.Context(),
			"session-1",
			map[string]any{"session_timestamp": "2026-07-03T10:00:00Z"},
		),
	)
	assert.NoError(
		t,
		s.Store.UpdateFields(
			t.Context(),
			"session-2",
			map[string]any{"session_timestamp": "2026-07-01T10:00:00Z"},
		),
	)
	assert.NoError(
		t,
		s.Store.UpdateFields(
			t.Context(),
			"session-3",
			map[string]any{"session_timestamp": "2026-07-02T10:00:00Z"},
		),
	)
	s.EditAlias("session-3", "charted")
	sessions, e := s.Store.UnnamedSessions(t.Context(), 0, 0)
	assert.NoError(t, e)
	assert.Count(t, 2, sessions)
	assert.String(t, "session-2", sessions[0].Identifier)
	assert.String(t, "session-1", sessions[1].Identifier)
}

func TestUnnamedSessionsLimit(t *testing.T) {
	s := store_tester.New(t)
	s.EnsureSession("session-1")
	s.EnsureSession("session-2")
	assert.NoError(
		t,
		s.Store.UpdateFields(
			t.Context(),
			"session-1",
			map[string]any{"session_timestamp": "2026-07-01T10:00:00Z"},
		),
	)
	assert.NoError(
		t,
		s.Store.UpdateFields(
			t.Context(),
			"session-2",
			map[string]any{"session_timestamp": "2026-07-02T10:00:00Z"},
		),
	)
	sessions, e := s.Store.UnnamedSessions(t.Context(), 1, 1)
	assert.NoError(t, e)
	assert.Count(t, 1, sessions)
	assert.String(t, "session-2", sessions[0].Identifier)
}
