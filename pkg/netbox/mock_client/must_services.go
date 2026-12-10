package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/netbox/service"
)

func (c *Client) MustServices(x context.Context) []*service.Service {
	result, e := c.Services(x)
	errors.PanicOnError(e)

	return result
}
