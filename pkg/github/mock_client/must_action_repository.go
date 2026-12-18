package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/github/repository"
)

func (c *Client) MustActionRepository(x context.Context) []*repository.Repository {
	result, e := c.ActionRepository(x)
	errors.PanicOnError(e)

	return result
}
