package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/netbox/device"
)

func (c *Client) MustDevices(x context.Context) []*device.Device {
	result, e := c.Devices(x)
	errors.PanicOnError(e)

	return result
}
