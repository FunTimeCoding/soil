package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/netbox/device_role"
)

func (c *Client) MustDeviceRole(
	x context.Context,
	n string,
) *device_role.Role {
	result, e := c.DeviceRole(x, n)
	errors.PanicOnError(e)

	return result
}
