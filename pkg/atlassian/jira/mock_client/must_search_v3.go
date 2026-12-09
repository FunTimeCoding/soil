package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/atlassian/jira/basic/response"
	"github.com/funtimecoding/soil/pkg/errors"
)

func (c *Client) MustSearchV3(
	x context.Context,
	query string,
	a ...any,
) []*response.Issue {
	result, e := c.SearchV3(x, query, a...)
	errors.PanicOnError(e)

	return result
}
