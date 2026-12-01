package query

import (
	"github.com/funtimecoding/soil/pkg/atlassian/face"
	"github.com/funtimecoding/soil/pkg/atlassian/jira/issue"
	"github.com/funtimecoding/soil/pkg/strings/join"
)

func Open(
	c face.JiraClient,
	project string,
) []*issue.Issue {
	return c.MustSearchFull(
		"project = '%s' AND status NOT IN (%s) ORDER BY key DESC",
		project,
		join.Comma(Quote(c.MustIssueOption().ClosedStatus)),
	)
}
