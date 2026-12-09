package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/atlassian/jira/issue"
	"github.com/funtimecoding/soil/pkg/errors"
)

func (c *Client) MustWatchedIssues(x context.Context) []*issue.Issue {
	result, e := c.WatchedIssues(x)
	errors.PanicOnError(e)

	return result
}
