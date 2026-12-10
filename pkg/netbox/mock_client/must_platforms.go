package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/netbox/platform"
)

func (c *Client) MustPlatforms(x context.Context) []*platform.Platform {
	result, e := c.Platforms(x)
	errors.PanicOnError(e)

	return result
}
