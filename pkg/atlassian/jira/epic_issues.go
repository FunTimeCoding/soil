package jira

import (
	"context"
	"github.com/funtimecoding/soil/pkg/atlassian/constant"
	"github.com/funtimecoding/soil/pkg/atlassian/jira/issue"
)

func (c *Client) EpicIssues(
	x context.Context,
	name string,
) ([]*issue.Issue, error) {
	return c.SearchFull(x, "%s = %s", constant.JiraParentEpic, name)
}
