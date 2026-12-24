package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/unit/service_tester"
	"testing"
)

func TestCheckConsistencyDiscoversUnregistered(t *testing.T) {
	s := service_tester.New(t)
	s.WriteSessionFile("jsonl-only", "test-session")
	assert.NoError(t, s.Transcript.PopulateCache(t.Context()))
	assert.NoError(t, s.Transcript.CheckConsistency(t.Context()))
	e := s.Store.GetSession("jsonl-only")
	assert.FatalNotNil(t, e)
	assert.String(t, "test-session", e.Slug)
	assert.True(t, e.Lines == 2)
	assert.Nil(t, e.Callsign)
	assert.String(t, "", e.Name)
}

func TestCheckConsistencySkipsExisting(t *testing.T) {
	s := service_tester.New(t)
	s.Store.EnsureSession("registered")
	s.WriteSessionFile("registered", "already-known")
	assert.NoError(t, s.Transcript.PopulateCache(t.Context()))
	assert.NoError(t, s.Transcript.CheckConsistency(t.Context()))
	e := s.Store.GetSession("registered")
	assert.NotNil(t, e.Callsign)
}

func TestBackfillSessionsEnriches(t *testing.T) {
	s := service_tester.New(t)
	s.Store.EnsureSession("session-1")
	s.WriteSessionFile("session-1", "my-slug")
	assert.NoError(t, s.Transcript.PopulateCache(t.Context()))
	assert.NoError(t, s.Transcript.BackfillSessions(t.Context()))
	e := s.Store.GetSession("session-1")
	assert.String(t, "my-slug", e.Slug)
	assert.True(t, e.Lines == 2)
	assert.String(t, "/home/user", e.WorkDirectory)
	assert.String(t, "main", e.Branch)
	assert.String(t, "can you help me fix the login bug", e.FirstMessage)
	assert.True(t, e.TurnCount == 2)
}
