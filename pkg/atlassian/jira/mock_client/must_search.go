package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/atlassian/jira/issue"
	"github.com/funtimecoding/soil/pkg/errors"
)

func (c *Client) MustSearch(
	x context.Context,
	query string,
	a ...any,
) []*issue.Issue {
	result, e := c.Search(x, query, a...)
	errors.PanicOnError(e)

	return result
}
