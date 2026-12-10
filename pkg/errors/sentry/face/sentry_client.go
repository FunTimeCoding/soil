package face

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/sentry/basic/response"
	"github.com/funtimecoding/soil/pkg/errors/sentry/issue"
	"github.com/funtimecoding/soil/pkg/errors/sentry/page"
)

type SentryClient interface {
	Close()
	DeleteIssue(
		x context.Context,
		organization string,
		identifier string,
	) error
	Event(
		x context.Context,
		organization string,
		project string,
		identifier string,
	) (*response.Event, error)
	IssueByIdentifier(
		x context.Context,
		organization string,
		identifier string,
	) (*response.Issue, error)
	IssueByShortIdentifier(
		x context.Context,
		organization string,
		identifier string,
	) (*issue.Issue, error)
	IssueEvents(
		x context.Context,
		organization string,
		identifier string,
		query string,
		limit int,
		cursor string,
	) (*page.Page[response.Event], error)
	IssueTagValues(
		x context.Context,
		organization string,
		identifier string,
		tag string,
		limit int,
	) ([]response.TagValue, error)
	Issues(
		x context.Context,
		organization string,
		projectIdentifier string,
		period string,
	) ([]*issue.Issue, error)
	IssuesSimple(
		x context.Context,
		organization string,
		projects []string,
		verbose bool,
	) ([]*issue.Issue, error)
	LatestEvent(
		x context.Context,
		organization string,
		issueIdentifier string,
	) (*response.Event, error)
	MustIssueByShortIdentifier(
		x context.Context,
		organization string,
		identifier string,
	) *issue.Issue
	MustIssues(
		x context.Context,
		organization string,
		projectIdentifier string,
		period string,
	) []*issue.Issue
	MustIssuesSimple(
		x context.Context,
		organization string,
		projects []string,
		verbose bool,
	) []*issue.Issue
	MustLatestEvent(
		x context.Context,
		organization string,
		issueIdentifier string,
	) *response.Event
	MustOrganizationProjects(
		x context.Context,
		organization string,
	) []response.Project
	MustOrganizations(x context.Context) []response.Organization
	MustProjects(x context.Context) []response.Project
	MustTeams(
		x context.Context,
		organization string,
	) []response.Team
	MustTrackedIssues(x context.Context) []*issue.Issue
	MustWhoami(x context.Context) *response.User
	OrganizationProjects(
		x context.Context,
		organization string,
	) ([]response.Project, error)
	Organizations(x context.Context) ([]response.Organization, error)
	Project(
		x context.Context,
		organization string,
		projectSlug string,
	) (*response.Project, error)
	Projects(x context.Context) ([]response.Project, error)
	Reachable(x context.Context) error
	Releases(
		x context.Context,
		organization string,
		query string,
		limit int,
	) ([]response.Release, error)
	SearchEvents(
		x context.Context,
		organization string,
		query string,
		project string,
		limit int,
		cursor string,
	) (*page.Page[response.EventRow], error)
	SearchIssues(
		x context.Context,
		organization string,
		query string,
		project string,
		limit int,
		cursor string,
	) (*page.Page[response.Issue], error)
	Teams(
		x context.Context,
		organization string,
	) ([]response.Team, error)
	TrackedIssues(x context.Context) ([]*issue.Issue, error)
	UpdateIssue(
		x context.Context,
		organization string,
		identifier string,
		status string,
		assignedTo string,
	) (*response.Issue, error)
	Whoami(x context.Context) (*response.User, error)
}
