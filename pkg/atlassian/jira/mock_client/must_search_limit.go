package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/atlassian/jira/issue"
	"github.com/funtimecoding/soil/pkg/errors"
)

func (c *Client) MustSearchLimit(
	x context.Context,
	limit int,
	query string,
	a ...any,
) []*issue.Issue {
	result, e := c.SearchLimit(x, limit, query, a...)
	errors.PanicOnError(e)

	return result
}
