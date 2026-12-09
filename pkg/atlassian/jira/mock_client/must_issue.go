package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/atlassian/jira/issue"
	"github.com/funtimecoding/soil/pkg/errors"
)

func (c *Client) MustIssue(
	x context.Context,
	key string,
) *issue.Issue {
	result, e := c.Issue(x, key)
	errors.PanicOnError(e)

	return result
}
