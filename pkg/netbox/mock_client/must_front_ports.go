package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/netbox/front_port"
)

func (c *Client) MustFrontPorts(x context.Context) []*front_port.Port {
	result, e := c.FrontPorts(x)
	errors.PanicOnError(e)

	return result
}
