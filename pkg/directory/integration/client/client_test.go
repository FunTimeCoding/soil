//go:build ci

package client

import (
	"context"
	"fmt"
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/directory"
	"github.com/funtimecoding/soil/pkg/directory/constant"
	"github.com/funtimecoding/soil/pkg/directory/directory_tester"
	"github.com/funtimecoding/soil/pkg/errors/conflict"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"github.com/funtimecoding/soil/pkg/errors/validation"
	"os"
	"testing"
)

func TestMain(m *testing.M) {
	directory_tester.Populate(context.Background(), directory.NewEnvironment())
	os.Exit(m.Run())
}

func TestServiceAccountWritesUsers(t *testing.T) {
	c := directory_tester.Service(t)
	name := directory.UserName(c.Base(), "authorized")
	assert.FatalOnError(
		t,
		c.Add(
			t.Context(),
			name,
			map[string][]string{
				constant.ClassAttribute:   {constant.PersonClass},
				constant.AccountAttribute: {"authorized"},
				constant.NameAttribute:    {"Authorized Person"},
				constant.SurnameAttribute: {"Person"},
			},
		),
	)

	defer func() { assert.FatalOnError(t, c.Delete(t.Context(), name)) }()
	assert.FatalOnError(
		t,
		c.SetPassword(t.Context(), name, "authorizedpassword"),
	)
	entry, e := c.Authenticate(t.Context(), "authorized", "authorizedpassword")
	assert.FatalOnError(t, e)
	assert.String(t, "authorized", entry.Account)
}

func TestServiceAccountRefusedOutsideScope(t *testing.T) {
	c := directory_tester.Service(t)
	e := c.Add(
		t.Context(),
		fmt.Sprintf("ou=elsewhere,%s", c.Base()),
		map[string][]string{
			constant.ClassAttribute: {"organizationalUnit"},
			"ou":                    {"elsewhere"},
		},
	)

	if e == nil {
		assert.FatalOnError(
			t,
			c.Delete(t.Context(), fmt.Sprintf("ou=elsewhere,%s", c.Base())),
		)
		t.Fatalf("expected the service account to be refused outside its scope")
	}
}

func TestServiceAccountRefusedOnConfiguration(t *testing.T) {
	c := directory_tester.Service(t)
	e := c.Modify(
		t.Context(),
		"olcDatabase={1}mdb,cn=config",
		map[string][]string{"olcDbIndex": {"uid eq"}},
	)

	if e == nil {
		t.Fatalf("expected the service account to be refused on cn=config")
	}
}

func TestAuthenticateMember(t *testing.T) {
	entry, e := directory.NewEnvironment().Authenticate(
		t.Context(),
		"member",
		"memberpassword",
	)
	assert.FatalOnError(t, e)
	assert.String(t, "member", entry.Account)
	assert.String(t, "member@example.test", entry.Mail)
	assert.String(t, "Member Person", entry.Name)
	assert.String(
		t,
		"uid=member,ou=people,dc=example,dc=test",
		entry.DistinguishedName,
	)

	if entry.Unique == "" {
		t.Errorf("expected a unique identifier")
	}
}

func TestAuthenticateByMail(t *testing.T) {
	entry, e := directory.NewEnvironment().Authenticate(
		t.Context(),
		"member@example.test",
		"memberpassword",
	)
	assert.FatalOnError(t, e)
	assert.String(t, "member", entry.Account)
}

func TestAuthenticateWrongPassword(t *testing.T) {
	_, e := directory.NewEnvironment().Authenticate(
		t.Context(),
		"member",
		"wrongpassword",
	)
	assert.True(t, validation.Is(e))
}

func TestAuthenticateUnknown(t *testing.T) {
	_, e := directory.NewEnvironment().Authenticate(
		t.Context(),
		"ghost",
		"anypassword",
	)
	assert.True(t, not_found.Is(e))
}

func TestAuthenticateFilterInjection(t *testing.T) {
	_, e := directory.NewEnvironment().Authenticate(
		t.Context(),
		"*",
		"memberpassword",
	)
	assert.True(t, not_found.Is(e))
}

func TestInGroupMember(t *testing.T) {
	member, e := directory.NewEnvironment().InGroup(t.Context(), "member")
	assert.FatalOnError(t, e)
	assert.True(t, member)
}

func TestInGroupOutsider(t *testing.T) {
	member, e := directory.NewEnvironment().InGroup(t.Context(), "outsider")
	assert.FatalOnError(t, e)
	assert.False(t, member)
}

func TestUniqueIdentifierStable(t *testing.T) {
	c := directory.NewEnvironment()
	first, e := c.Authenticate(t.Context(), "member", "memberpassword")
	assert.FatalOnError(t, e)
	second, f := c.Authenticate(t.Context(), "member", "memberpassword")
	assert.FatalOnError(t, f)
	assert.String(t, first.Unique, second.Unique)
}

func TestAddModifyDelete(t *testing.T) {
	c := directory.NewEnvironment()
	name := directory.UserName(c.Base(), "written")
	assert.FatalOnError(
		t,
		c.Add(t.Context(), name, directory_tester.Attributes("written")),
	)
	found, e := c.Search(
		t.Context(),
		"(uid=written)",
		[]string{constant.NameAttribute, constant.SurnameAttribute},
	)
	assert.FatalOnError(t, e)
	assert.Count(t, 1, found)
	assert.String(t, "written", found[0].Attributes[constant.NameAttribute][0])
	assert.FatalOnError(
		t,
		c.Modify(
			t.Context(),
			name,
			map[string][]string{constant.NameAttribute: {"Renamed Person"}},
		),
	)
	after, f := c.Search(
		t.Context(),
		"(uid=written)",
		[]string{constant.NameAttribute},
	)
	assert.FatalOnError(t, f)
	assert.String(
		t,
		"Renamed Person",
		after[0].Attributes[constant.NameAttribute][0],
	)
	assert.FatalOnError(t, c.Delete(t.Context(), name))
	gone, g := c.Search(
		t.Context(),
		"(uid=written)",
		[]string{constant.NameAttribute},
	)
	assert.FatalOnError(t, g)
	assert.Count(t, 0, gone)
}

func TestAddDuplicateConflicts(t *testing.T) {
	c := directory.NewEnvironment()
	name := directory.UserName(c.Base(), "duplicate")
	assert.FatalOnError(
		t,
		c.Add(t.Context(), name, directory_tester.Attributes("duplicate")),
	)

	defer func() { assert.FatalOnError(t, c.Delete(t.Context(), name)) }()
	assert.True(
		t,
		conflict.Is(
			c.Add(t.Context(), name, directory_tester.Attributes("duplicate")),
		),
	)
}

func TestDeleteMissingNotFound(t *testing.T) {
	c := directory.NewEnvironment()
	assert.True(
		t,
		not_found.Is(
			c.Delete(t.Context(), directory.UserName(c.Base(), "ghost")),
		),
	)
}

func TestModifyMissingNotFound(t *testing.T) {
	c := directory.NewEnvironment()
	assert.True(
		t,
		not_found.Is(
			c.Modify(
				t.Context(),
				directory.UserName(c.Base(), "ghost"),
				map[string][]string{constant.NameAttribute: {"Nobody"}},
			),
		),
	)
}

func TestSetPasswordAuthenticates(t *testing.T) {
	c := directory.NewEnvironment()
	name := directory.UserName(c.Base(), "rotated")
	attributes := directory_tester.Attributes("rotated")
	attributes[constant.PasswordAttribute] = []string{"firstpassword"}
	assert.FatalOnError(t, c.Add(t.Context(), name, attributes))

	defer func() { assert.FatalOnError(t, c.Delete(t.Context(), name)) }()
	assert.FatalOnError(t, c.SetPassword(t.Context(), name, "secondpassword"))
	entry, e := c.Authenticate(t.Context(), "rotated", "secondpassword")
	assert.FatalOnError(t, e)
	assert.String(t, "rotated", entry.Account)
}

func TestDeleteRemovesAuthentication(t *testing.T) {
	c := directory.NewEnvironment()
	name := directory.UserName(c.Base(), "transient")
	attributes := directory_tester.Attributes("transient")
	attributes[constant.PasswordAttribute] = []string{"transientpassword"}
	assert.FatalOnError(t, c.Add(t.Context(), name, attributes))
	_, e := c.Authenticate(t.Context(), "transient", "transientpassword")
	assert.FatalOnError(t, e)
	assert.FatalOnError(t, c.Delete(t.Context(), name))
	_, f := c.Authenticate(t.Context(), "transient", "transientpassword")
	assert.True(t, not_found.Is(f))
}
