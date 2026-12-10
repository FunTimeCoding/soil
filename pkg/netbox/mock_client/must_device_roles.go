package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/netbox/device_role"
)

func (c *Client) MustDeviceRoles(x context.Context) []*device_role.Role {
	result, e := c.DeviceRoles(x)
	errors.PanicOnError(e)

	return result
}
