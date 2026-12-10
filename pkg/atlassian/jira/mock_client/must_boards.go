package mock_client

import (
	"context"
	"github.com/andygrunwald/go-jira"
	"github.com/funtimecoding/soil/pkg/errors"
)

func (c *Client) MustBoards(x context.Context) []*jira.Board {
	result, e := c.Boards(x)
	errors.PanicOnError(e)

	return result
}
