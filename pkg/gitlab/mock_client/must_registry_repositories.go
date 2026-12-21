package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/gitlab/registry_repository"
)

func (c *Client) MustRegistryRepositories(
	x context.Context,
	project int64,
	panicForbidden bool,
) []*registry_repository.Repository {
	result, e := c.RegistryRepositories(x, project, panicForbidden)
	errors.Panic(e)

	return result
}
