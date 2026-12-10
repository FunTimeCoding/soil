package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/netbox/device"
)

func (c *Client) MustDevice(
	x context.Context,
	n string,
) *device.Device {
	result, e := c.Device(x, n)
	errors.PanicOnError(e)

	return result
}
