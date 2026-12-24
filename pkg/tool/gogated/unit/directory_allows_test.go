package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/directory/mock_client"
	"github.com/funtimecoding/soil/pkg/errors/unavailable"
	"github.com/funtimecoding/soil/pkg/tool/gogated/constant"
	"github.com/funtimecoding/soil/pkg/tool/gogated/types/user_query"
	"github.com/funtimecoding/soil/pkg/tool/gogated/unit/base"
	"github.com/funtimecoding/soil/pkg/tool/gogated/unit/directory_tester"
	"testing"
)

func TestAllowsWithoutDirectory(t *testing.T) {
	assert.True(t, base.New(t).Allows("anything"))
}

func TestAllowsLocalUser(t *testing.T) {
	d := mock_client.New("")
	b := base.New(t, base.WithDirectory(d))
	row, e := b.Store().User(
		t.Context(),
		user_query.New().Mail(constant.FixtureMail),
	)
	assert.NoError(t, e)
	assert.True(t, b.Allows(row.Identifier))
}

func TestAllowsDirectoryMember(t *testing.T) {
	d := mock_client.New("")
	d.AddEntry("unique-1", "member", "member@example.test", "secret", true)
	b := base.New(t, base.WithDirectory(d))
	row, e := b.Service().AuthenticateUser(
		t.Context(),
		"member@example.test",
		"secret",
		constant.SourceDirectory,
	)
	assert.NoError(t, e)
	assert.True(t, b.Allows(row.Identifier))
}

func TestRevokesAfterGroupRemoval(t *testing.T) {
	d := mock_client.New("")
	d.AddEntry("unique-1", "member", "member@example.test", "secret", true)
	b := base.New(t, base.WithDirectory(d))
	row, e := b.Service().AuthenticateUser(
		t.Context(),
		"member@example.test",
		"secret",
		constant.SourceDirectory,
	)
	assert.NoError(t, e)
	d.SetMember("member", false)
	assert.False(t, b.Allows(row.Identifier))
}

func TestUnreachableDirectoryCannotConfirmMembership(t *testing.T) {
	d := mock_client.New("")
	d.AddEntry("unique-1", "member", "member@example.test", "secret", true)
	b := base.New(t, base.WithDirectory(d))
	row, e := b.Service().AuthenticateUser(
		t.Context(),
		"member@example.test",
		"secret",
		constant.SourceDirectory,
	)
	assert.NoError(t, e)
	d.Failure = directory_tester.Unreachable()
	allowed, f := b.Service().DirectoryAllows(t.Context(), row.Identifier)
	assert.False(t, allowed)
	assert.True(t, unavailable.Is(f))
}

func TestAllowsUnknownIdentifierRefused(t *testing.T) {
	d := mock_client.New("")
	b := base.New(t, base.WithDirectory(d))
	assert.False(t, b.Allows("missing"))
}
