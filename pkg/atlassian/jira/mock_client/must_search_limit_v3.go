package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/atlassian/jira/basic/response"
	"github.com/funtimecoding/soil/pkg/errors"
)

func (c *Client) MustSearchLimitV3(
	x context.Context,
	limit int,
	query string,
	a ...any,
) []*response.Issue {
	result, e := c.SearchLimitV3(x, limit, query, a...)
	errors.PanicOnError(e)

	return result
}
