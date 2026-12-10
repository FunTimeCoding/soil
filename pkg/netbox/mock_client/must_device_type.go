package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/netbox/device_type"
)

func (c *Client) MustDeviceType(
	x context.Context,
	n string,
) *device_type.Type {
	result, e := c.DeviceType(x, n)
	errors.PanicOnError(e)

	return result
}
