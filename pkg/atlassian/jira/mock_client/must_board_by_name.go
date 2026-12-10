package mock_client

import (
	"context"
	"github.com/andygrunwald/go-jira"
	"github.com/funtimecoding/soil/pkg/errors"
)

func (c *Client) MustBoardByName(
	x context.Context,
	name string,
) *jira.Board {
	result, e := c.BoardByName(x, name)
	errors.PanicOnError(e)

	return result
}
