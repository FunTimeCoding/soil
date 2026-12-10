package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/netbox/power_port"
)

func (c *Client) MustPowerPorts(x context.Context) []*power_port.Port {
	result, e := c.PowerPorts(x)
	errors.PanicOnError(e)

	return result
}
