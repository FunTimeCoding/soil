package constant

import "github.com/funtimecoding/soil/pkg/identity"

var Identity = identity.New(
	"gosentryd",
	"Sentry error tracking bridge",
	"gosentryd",
).WithInstructions(
	"Error tracking and triage. Search unresolved issues, inspect stack traces and events, delete resolved errors. Check after deploying new service versions.",
)

const (
	Whoami            = "whoami"
	FindOrganizations = "find_organizations"
	FindProjects      = "find_projects"
	FindReleases      = "find_releases"
	SearchIssues      = "search_issues"
	GetIssue          = "get_issue"
	GetIssueTagValues = "get_issue_tag_values"
	SearchIssueEvents = "search_issue_events"
	SearchEvents      = "search_events"
	UpdateIssue       = "update_issue"
	GetIssueEvent     = "get_issue_event"
	GetEvent          = "get_event"
	DeleteIssue       = "delete_issue"
)

const (
	IssuesKey = "issues"
	EventsKey = "events"

	CursorDescription = "The previous answer's cursor, for its next page; empty on the last page"
)

const SentryPeer = "sentry upstream"
const (
	UnresolvedStatus = "unresolved"
	ResolvedStatus   = "resolved"
)
