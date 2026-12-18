package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/github/repository"
)

func (c *Client) MustSearchRepository(
	x context.Context,
	query string,
	a ...any,
) []*repository.Repository {
	result, e := c.SearchRepository(x, query, a...)
	errors.PanicOnError(e)

	return result
}
