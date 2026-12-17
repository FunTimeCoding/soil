//go:build local

package sentry

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/errors/constant"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"github.com/funtimecoding/soil/pkg/errors/sentry"
	"github.com/funtimecoding/soil/pkg/errors/sentry/types/issue_query"
	"github.com/funtimecoding/soil/pkg/system/environment"
	"testing"
)

func TestWhoamiAndOrganizationsRead(t *testing.T) {
	c := sentry.NewEnvironment()
	defer c.Close()
	u, e := c.Whoami(t.Context())
	assert.FatalOnError(t, e)
	assert.True(t, u.Identifier != "")
	organizations, f := c.Organizations(t.Context())
	assert.FatalOnError(t, f)
	assert.NotEmpty(t, organizations)
}

func TestMissingIssueIsNotFound(t *testing.T) {
	owned := sentry.NewEnvironment()
	defer owned.Close()
	_, e := owned.Issue(
		t.Context(),
		issue_query.New().
			Organization(environment.Required(constant.OrganizationEnvironment)).
			Identifier("999999999"),
	)
	assert.True(t, not_found.Is(e))
}

func TestMissingShortIssueIsNotFound(t *testing.T) {
	owned := sentry.NewEnvironment()
	defer owned.Close()
	_, e := owned.Issue(
		t.Context(),
		issue_query.New().
			Organization(environment.Required(constant.OrganizationEnvironment)).
			Short("NOWHERE-999999"),
	)
	assert.True(t, not_found.Is(e))
}
