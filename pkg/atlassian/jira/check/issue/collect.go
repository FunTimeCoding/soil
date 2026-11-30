package issue

import (
	"github.com/funtimecoding/soil/pkg/atlassian/jira"
	"github.com/funtimecoding/soil/pkg/atlassian/jira/check/issue/option"
	"github.com/funtimecoding/soil/pkg/atlassian/jira/issue"
	"github.com/funtimecoding/soil/pkg/atlassian/jira/query"
)

func collect(
	c *jira.Client,
	o *option.Issue,
) []*issue.Issue {
	return query.Open(c, o.Project)
}
