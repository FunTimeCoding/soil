package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/github/container"
)

func (c *Client) MustPackages(x context.Context, user string) []*container.Container {
	result, e := c.Packages(x, user)
	errors.Panic(e)

	return result
}
