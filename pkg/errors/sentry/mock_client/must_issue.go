package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/errors/sentry/issue"
	"github.com/funtimecoding/soil/pkg/errors/sentry/types/issue_query"
)

func (c *Client) MustIssue(
	x context.Context,
	q *issue_query.Query,
) *issue.Issue {
	result, e := c.Issue(x, q)
	errors.PanicOnError(e)

	return result
}
