package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/google/go-github/v93/github"
)

func (c *Client) MustRepositories(x context.Context, owner string) []*github.Repository {
	result, e := c.Repositories(x, owner)
	errors.PanicOnError(e)

	return result
}
