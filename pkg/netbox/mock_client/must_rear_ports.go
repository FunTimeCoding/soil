package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/netbox/rear_port"
)

func (c *Client) MustRearPorts(x context.Context) []*rear_port.Port {
	result, e := c.RearPorts(x)
	errors.PanicOnError(e)

	return result
}
