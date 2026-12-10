package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/netbox/device"
)

func (c *Client) MustTagDevices(
	x context.Context,
	s string,
) []*device.Device {
	result, e := c.TagDevices(x, s)
	errors.PanicOnError(e)

	return result
}
