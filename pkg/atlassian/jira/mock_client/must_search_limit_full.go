package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/atlassian/jira/issue"
	"github.com/funtimecoding/soil/pkg/errors"
)

func (c *Client) MustSearchLimitFull(
	x context.Context,
	limit int,
	query string,
	a ...any,
) []*issue.Issue {
	result, e := c.SearchLimitFull(x, limit, query, a...)
	errors.PanicOnError(e)

	return result
}
