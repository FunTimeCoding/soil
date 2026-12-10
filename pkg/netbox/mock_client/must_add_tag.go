package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/netbox/device"
)

func (c *Client) MustAddTag(
	x context.Context,
	deviceName string,
	tag string,
) *device.Device {
	result, e := c.AddTag(x, deviceName, tag)
	errors.PanicOnError(e)

	return result
}
