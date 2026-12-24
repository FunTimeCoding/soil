package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/constant"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/types/argument/edit_session"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/unit/store_tester"
	"testing"
)

func TestSetAndGetAlias(t *testing.T) {
	s := store_tester.New(t)
	s.EnsureSession("session-1")
	s.EditAlias("session-1", "my-project")
	assert.String(t, "my-project", s.GetSession("session-1").AliasValue())
}

func TestSetAliasOverwrite(t *testing.T) {
	s := store_tester.New(t)
	s.EnsureSession("session-1")
	s.EditAlias("session-1", "first-name")
	s.EditAlias("session-1", "second-name")
	assert.String(t, "second-name", s.GetSession("session-1").AliasValue())
}

func TestSetAndGetDescription(t *testing.T) {
	s := store_tester.New(t)
	s.EnsureSession("session-1")
	s.EditDescription("session-1", "Fixed the auth bug")
	assert.String(
		t,
		"Fixed the auth bug",
		s.GetSession("session-1").Description,
	)
}

func TestSetDescriptionWithoutAlias(t *testing.T) {
	s := store_tester.New(t)
	s.EnsureSession("session-1")
	s.EditDescription("session-1", "Standalone description")
	e := s.GetSession("session-1")
	assert.String(t, "", e.AliasValue())
	assert.String(t, "Standalone description", e.Description)
}

func TestSetAliasAndDescriptionIndependently(t *testing.T) {
	s := store_tester.New(t)
	s.EnsureSession("session-1")
	s.EditAlias("session-1", "my-project")
	s.EditDescription("session-1", "Refactored the CLI")
	e := s.GetSession("session-1")
	assert.String(t, "my-project", e.AliasValue())
	assert.String(t, "Refactored the CLI", e.Description)
}

func TestSetBothAtOnce(t *testing.T) {
	s := store_tester.New(t)
	s.EnsureSession("session-1")
	s.Edit(
		"session-1",
		edit_session.New().
			WithAlias("my-project").
			WithDescription("Refactored the CLI"),
	)
	e := s.GetSession("session-1")
	assert.String(t, "my-project", e.AliasValue())
	assert.String(t, "Refactored the CLI", e.Description)
}

func TestSetDescriptionDoesNotClearAlias(t *testing.T) {
	s := store_tester.New(t)
	s.EnsureSession("session-1")
	s.EditAlias("session-1", "my-project")
	s.EditDescription("session-1", "New description")
	assert.String(t, "my-project", s.GetSession("session-1").AliasValue())
}

func TestSetAliasDoesNotClearDescription(t *testing.T) {
	s := store_tester.New(t)
	s.EnsureSession("session-1")
	s.EditDescription("session-1", "Important work")
	s.EditAlias("session-1", "renamed")
	assert.String(t, "Important work", s.GetSession("session-1").Description)
}

func TestEditTopic(t *testing.T) {
	s := store_tester.New(t)
	s.EnsureSession("session-1")
	s.Edit("session-1", edit_session.New().WithTopic("debugging auth"))
	assert.String(t, "debugging auth", s.GetSession("session-1").Topic)
}

func TestNoOpEdit(t *testing.T) {
	s := store_tester.New(t)
	s.EnsureSession("session-1")
	s.EditAlias("session-1", constant.FixtureAlias)
	s.Edit("session-1", edit_session.New())
	assert.String(t, "before", s.GetSession("session-1").AliasValue())
}

func TestResolveByAlias(t *testing.T) {
	s := store_tester.New(t)
	s.EnsureSession("session-1")
	s.EditAlias("session-1", "my-project")
	resolved, e := s.Store.ResolveSessionIdentifier(t.Context(), "my-project")
	assert.NoError(t, e)
	assert.True(t, resolved.Found())
	assert.String(t, "session-1", resolved.Identifier())
}

func TestResolveByIdentifier(t *testing.T) {
	s := store_tester.New(t)
	s.EnsureSession("session-1")
	resolved, e := s.Store.ResolveSessionIdentifier(t.Context(), "session-1")
	assert.NoError(t, e)
	assert.True(t, resolved.Found())
	assert.String(t, "session-1", resolved.Identifier())
}

func TestAliasedSessions(t *testing.T) {
	s := store_tester.New(t)
	s.EnsureSession("session-1")
	s.EnsureSession("session-2")
	s.EnsureSession("session-3")
	s.EditAlias("session-1", "first")
	s.EditAlias("session-2", "second")
	aliased, e := s.Store.AliasedSessions(t.Context())
	assert.NoError(t, e)
	assert.Count(t, 2, aliased)
}
