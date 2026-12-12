package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/netbox/device"
)

func (c *Client) MustRackDevices(
	x context.Context,
	i int64,
) []*device.Device {
	result, e := c.RackDevices(x, i)
	errors.PanicOnError(e)

	return result
}
