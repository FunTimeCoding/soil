package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/github/container"
)

func (c *Client) MustPackages(x context.Context, user string) []*container.Container {
	result, e := c.Packages(x, user)
	errors.PanicOnError(e)

	return result
}
