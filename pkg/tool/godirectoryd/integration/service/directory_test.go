//go:build ci

package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/directory"
	"github.com/funtimecoding/soil/pkg/directory/directory_tester"
	"github.com/funtimecoding/soil/pkg/errors/conflict"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"github.com/funtimecoding/soil/pkg/tool/godirectoryd/unit/service_tester"
	"os"
	"testing"
)

func TestMain(m *testing.M) {
	directory_tester.Bootstrap(context.Background(), directory.NewEnvironment())
	os.Exit(m.Run())
}

func TestUserLifecycle(t *testing.T) {
	s := service_tester.Stack(t)
	created, e := s.CreateUser(
		t.Context(),
		"lifecycle",
		"Lifecycle Person",
		"Person",
		"lifecycle@example.test",
		"lifecyclepassword",
	)
	assert.FatalOnError(t, e)
	assert.String(t, "lifecycle", created.Account)
	assert.String(t, "lifecycle@example.test", created.Mail)

	if created.Unique == "" {
		t.Errorf("expected a unique identifier")
	}

	modified, f := s.ModifyUser(
		t.Context(),
		"lifecycle",
		"",
		"",
		"moved@example.test",
	)
	assert.FatalOnError(t, f)
	assert.String(t, "moved@example.test", modified.Mail)
	assert.String(t, created.Unique, modified.Unique)
	assert.FatalOnError(t, s.DeleteUser(t.Context(), "lifecycle"))
	_, g := s.User(t.Context(), "lifecycle")
	assert.True(t, not_found.Is(g))
}

func TestCreateUserDuplicateConflicts(t *testing.T) {
	s := service_tester.Stack(t)
	_, e := s.CreateUser(t.Context(), "twice", "Twice", "Person", "", "")
	assert.FatalOnError(t, e)

	defer func() { assert.FatalOnError(t, s.DeleteUser(t.Context(), "twice")) }()
	_, f := s.CreateUser(t.Context(), "twice", "Twice", "Person", "", "")
	assert.True(t, conflict.Is(f))
}

func TestSetPasswordThenAuthenticate(t *testing.T) {
	s := service_tester.Stack(t)
	_, e := s.CreateUser(
		t.Context(),
		"rotate",
		"Rotate",
		"Person",
		"",
		"firstpassword",
	)
	assert.FatalOnError(t, e)

	defer func() { assert.FatalOnError(t, s.DeleteUser(t.Context(), "rotate")) }()
	assert.FatalOnError(
		t,
		s.SetPassword(t.Context(), "rotate", "secondpassword"),
	)
	entry, f := directory.NewEnvironment().Authenticate(
		t.Context(),
		"rotate",
		"secondpassword",
	)
	assert.FatalOnError(t, f)
	assert.String(t, "rotate", entry.Account)
}

func TestGroupLifecycle(t *testing.T) {
	s := service_tester.Stack(t)
	created, e := s.CreateGroup(t.Context(), "editors")
	assert.FatalOnError(t, e)
	assert.String(t, "editors", created.Name)
	assert.Greater(t, 4999, created.Number)

	defer func() {
		assert.FatalOnError(t, s.DeleteGroup(t.Context(), "editors"))
	}()
	_, f := s.CreateUser(t.Context(), "joiner", "Joiner", "Person", "", "")
	assert.FatalOnError(t, f)

	defer func() { assert.FatalOnError(t, s.DeleteUser(t.Context(), "joiner")) }()
	joined, g := s.AddMember(t.Context(), "editors", "joiner")
	assert.FatalOnError(t, g)
	assert.Count(t, 1, joined.Member)
	assert.String(t, "joiner", joined.Member[0])
	_, h := s.AddMember(t.Context(), "editors", "joiner")
	assert.True(t, conflict.Is(h))
	left, j := s.RemoveMember(t.Context(), "editors", "joiner")
	assert.FatalOnError(t, j)
	assert.Count(t, 0, left.Member)
}

func TestAddMemberUnknownUser(t *testing.T) {
	s := service_tester.Stack(t)
	_, e := s.CreateGroup(t.Context(), "empty")
	assert.FatalOnError(t, e)

	defer func() { assert.FatalOnError(t, s.DeleteGroup(t.Context(), "empty")) }()
	_, f := s.AddMember(t.Context(), "empty", "ghost")
	assert.True(t, not_found.Is(f))
}

func TestGroupNumberIncrements(t *testing.T) {
	s := service_tester.Stack(t)
	first, e := s.CreateGroup(t.Context(), "alfa")
	assert.FatalOnError(t, e)

	defer func() { assert.FatalOnError(t, s.DeleteGroup(t.Context(), "alfa")) }()
	second, f := s.CreateGroup(t.Context(), "bravo")
	assert.FatalOnError(t, f)

	defer func() { assert.FatalOnError(t, s.DeleteGroup(t.Context(), "bravo")) }()
	assert.Integer(t, first.Number+1, second.Number)
}
