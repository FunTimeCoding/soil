package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/atlassian/jira/issue"
)

func (c *Client) WatchedIssues(x context.Context) ([]*issue.Issue, error) {
	return c.SearchFull(x, "issue in watchedIssues() ORDER BY key ASC")
}
