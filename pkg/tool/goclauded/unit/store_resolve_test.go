package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/unit/store_tester"
	"testing"
)

func TestResolveByName(t *testing.T) {
	s := store_tester.New(t)
	r := s.EnsureSession("session-1")
	resolved, e := s.Store.ResolveCallsign(t.Context(), r.Callsign)
	assert.NoError(t, e)
	assert.String(t, "session-1", resolved)
}

func TestResolveByNameNotFound(t *testing.T) {
	s := store_tester.New(t)
	resolved, e := s.Store.ResolveCallsign(t.Context(), "nonexistent")
	assert.NoError(t, e)
	assert.String(t, "", resolved)
}

func TestAliasOwner(t *testing.T) {
	s := store_tester.New(t)
	s.EnsureSession("session-1")
	s.EditAlias("session-1", "my-alias")
	owner, e := s.Store.AliasOwner(t.Context(), "my-alias")
	assert.NoError(t, e)
	assert.String(t, "session-1", owner)
}

func TestAliasOwnerNotFound(t *testing.T) {
	s := store_tester.New(t)
	owner, e := s.Store.AliasOwner(t.Context(), "nonexistent")
	assert.NoError(t, e)
	assert.String(t, "", owner)
}

func TestSessionByName(t *testing.T) {
	s := store_tester.New(t)
	r := s.EnsureSession("session-1")
	result, e := s.Store.CallsignSession(t.Context(), r.Callsign)
	assert.NoError(t, e)
	assert.String(t, "session-1", result.Identifier)
}

func TestSessionByNameNotFound(t *testing.T) {
	s := store_tester.New(t)
	result, e := s.Store.CallsignSession(t.Context(), "nonexistent")
	assert.NoError(t, e)
	assert.Nil(t, result)
}
