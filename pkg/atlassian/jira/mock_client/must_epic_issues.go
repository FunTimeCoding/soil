package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/atlassian/jira/issue"
	"github.com/funtimecoding/soil/pkg/errors"
)

func (c *Client) MustEpicIssues(
	x context.Context,
	name string,
) []*issue.Issue {
	result, e := c.EpicIssues(x, name)
	errors.PanicOnError(e)

	return result
}
