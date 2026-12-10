package mock_client

import (
	"context"
	"github.com/andygrunwald/go-jira"
	"github.com/funtimecoding/soil/pkg/errors"
)

func (c *Client) MustBoardSprints(
	x context.Context,
	identifier int,
) []*jira.Sprint {
	result, e := c.BoardSprints(x, identifier)
	errors.PanicOnError(e)

	return result
}
