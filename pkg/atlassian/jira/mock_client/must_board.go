package mock_client

import (
	"context"
	"github.com/andygrunwald/go-jira"
	"github.com/funtimecoding/soil/pkg/atlassian/jira/types/board_query"
	"github.com/funtimecoding/soil/pkg/errors"
)

func (c *Client) MustBoard(
	x context.Context,
	q *board_query.Query,
) *jira.Board {
	result, e := c.Board(x, q)
	errors.PanicOnError(e)

	return result
}
