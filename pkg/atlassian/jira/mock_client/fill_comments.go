package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/atlassian/jira/issue"
)

func (c *Client) FillComments(
	context.Context,
	[]*issue.Issue,
) error {
	if c.Failure != nil {
		return c.Failure
	}

	return c.failures.Caller()
}
