package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"github.com/funtimecoding/soil/pkg/errors/unavailable"
	"github.com/funtimecoding/soil/pkg/github/unit/client_tester"
	"github.com/funtimecoding/soil/pkg/web/upstream_server"
	"net/http"
	"slices"
	"strings"
	"testing"
)

func TestEveryOperationClassifiesMissingResource(t *testing.T) {
	s := upstream_server.New(
		t,
		upstream_server.WithStatus(http.StatusNotFound),
		upstream_server.WithAnswer(`{"message":"Not Found"}`),
	)
	c := client_tester.New(t, s.URL)
	operations := map[string]func() error{
		"ActionRepository": func() error {
			_, e := c.ActionRepository(t.Context())

			return e
		},
		"DeletePackageVersion": func() error {
			return c.DeletePackageVersion(t.Context(), "alfa", 1)
		},
		"DeleteRun": func() error {
			return c.DeleteRun(t.Context(), "alfa", "bravo", 1)
		},
		"DeleteTag": func() error {
			return c.DeleteTag(t.Context(), "alfa", "bravo", "charlie")
		},
		"FailedRuns": func() error {
			_, e := c.FailedRuns(t.Context(), false)

			return e
		},
		"Issues": func() error {
			_, e := c.Issues(t.Context())

			return e
		},
		"Jobs": func() error {
			_, e := c.Jobs(t.Context(), "alfa", "bravo", 1)

			return e
		},
		"LatestRuns": func() error {
			_, e := c.LatestRuns(t.Context(), "alfa", "bravo")

			return e
		},
		"Notifications": func() error {
			_, e := c.Notifications(t.Context())

			return e
		},
		"OpenUserIssues": func() error {
			_, e := c.OpenUserIssues(t.Context())

			return e
		},
		"Organizations": func() error {
			_, e := c.Organizations(t.Context(), "alfa")

			return e
		},
		"PackageVersions": func() error {
			_, e := c.PackageVersions(t.Context(), "alfa")

			return e
		},
		"Packages": func() error {
			_, e := c.Packages(t.Context(), "alfa")

			return e
		},
		"ProjectIssues": func() error {
			_, e := c.ProjectIssues(t.Context(), "alfa", "bravo")

			return e
		},
		"ProjectRuns": func() error {
			_, e := c.ProjectRuns(t.Context(), "alfa", "bravo")

			return e
		},
		"PullRequests": func() error {
			_, e := c.PullRequests(t.Context(), "alfa", "bravo")

			return e
		},
		"Reachable": func() error {
			return c.Reachable(t.Context())
		},
		"Releases": func() error {
			_, e := c.Releases(t.Context(), "alfa", "bravo")

			return e
		},
		"Repositories": func() error {
			_, e := c.Repositories(t.Context(), "alfa")

			return e
		},
		"Runs": func() error {
			_, e := c.Runs(t.Context(), false, false)

			return e
		},
		"SearchCode": func() error {
			_, e := c.SearchCode(t.Context(), "alfa")

			return e
		},
		"SearchIssue": func() error {
			_, e := c.SearchIssue(t.Context(), "alfa")

			return e
		},
		"SearchRepository": func() error {
			_, e := c.SearchRepository(t.Context(), "alfa")

			return e
		},
		"Tags": func() error {
			_, e := c.Tags(t.Context(), "alfa", "bravo")

			return e
		},
		"User": func() error {
			_, e := c.User(t.Context())

			return e
		},
		"Workflows": func() error {
			_, e := c.Workflows(t.Context(), "alfa", "bravo")

			return e
		},
	}
	var missed []string

	for name, operation := range operations {
		if !not_found.Is(operation()) {
			missed = append(missed, name)
		}
	}

	slices.Sort(missed)
	assert.String(t, "", strings.Join(missed, ", "))
}

func TestBranchRequestDuringOutageIsUnavailable(t *testing.T) {
	s := upstream_server.New(
		t,
		upstream_server.WithStatus(http.StatusServiceUnavailable),
		upstream_server.WithAnswer(`{"message":"Service Unavailable"}`),
	)
	c := client_tester.New(t, s.URL)
	_, e := c.BranchRequest(t.Context(), "alfa", "bravo", "charlie")
	assert.True(t, unavailable.Is(e))
	_, _, f := c.FindBranchRequest(t.Context(), "alfa", "bravo", "charlie")
	assert.True(t, unavailable.Is(f))
}
