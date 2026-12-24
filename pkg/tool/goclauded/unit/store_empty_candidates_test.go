package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/unit/store_tester"
	"testing"
	"time"
)

func TestClosedEmptyCandidates(t *testing.T) {
	s := store_tester.New(t)
	s.EnsureSession("empty-closed")
	s.EnsureSession("empty-open")
	s.EnsureSession("logged-closed")
	assert.NoError(
		t,
		s.Store.UpdateFields(
			t.Context(),
			"logged-closed",
			map[string]any{"lines": 12},
		),
	)
	assert.NoError(t, s.Store.MarkClosed(t.Context(), "empty-closed", "logout"))
	assert.NoError(
		t,
		s.Store.MarkClosed(t.Context(), "logged-closed", "logout"),
	)
	result, e := s.Store.ClosedEmptyCandidates(t.Context())
	assert.NoError(t, e)
	assert.Count(t, 1, result)
	assert.String(t, "empty-closed", result[0].Identifier)
}

func TestStaleEmptyCandidates(t *testing.T) {
	s := store_tester.New(t)
	s.EnsureSession("stale")
	s.EnsureSession("already-closed")
	s.EnsureSession("spoken")
	assert.NoError(
		t,
		s.Store.UpdateFields(
			t.Context(),
			"spoken",
			map[string]any{"turn_count": 3},
		),
	)
	assert.NoError(
		t,
		s.Store.MarkClosed(t.Context(), "already-closed", "logout"),
	)
	now := s.Clock()()
	result, e := s.Store.StaleEmptyCandidates(t.Context(), now.Add(time.Hour))
	assert.NoError(t, e)
	assert.Count(t, 1, result)
	assert.String(t, "stale", result[0].Identifier)
	none, f := s.Store.StaleEmptyCandidates(t.Context(), now.Add(-time.Hour))
	assert.NoError(t, f)
	assert.Count(t, 0, none)
}

func TestStaleEmptyCandidatesRespectLogActivity(t *testing.T) {
	s := store_tester.New(t)
	s.EnsureSession("touched")
	now := s.Clock()()
	assert.NoError(
		t,
		s.Store.UpdateFields(
			t.Context(),
			"touched",
			map[string]any{"last_activity_time": now.Add(time.Hour)},
		),
	)
	result, e := s.Store.StaleEmptyCandidates(t.Context(), now.Add(time.Minute))
	assert.NoError(t, e)
	assert.Count(t, 0, result)
}
