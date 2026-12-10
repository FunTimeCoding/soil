package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/atlassian/jira/board_limit"
	"github.com/funtimecoding/soil/pkg/errors"
)

func (c *Client) MustBoardLimits(
	x context.Context,
	identifier int,
) []*board_limit.Limit {
	result, e := c.BoardLimits(x, identifier)
	errors.PanicOnError(e)

	return result
}
