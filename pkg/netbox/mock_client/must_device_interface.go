package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/netbox/device"
	"github.com/funtimecoding/soil/pkg/netbox/network"
)

func (c *Client) MustDeviceInterface(
	x context.Context,
	d *device.Device,
	name string,
) *network.Interface {
	result, e := c.DeviceInterface(x, d, name)
	errors.PanicOnError(e)

	return result
}
