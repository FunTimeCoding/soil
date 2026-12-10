package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/device"
)

func (c *Client) SetDeviceTenant(
	x context.Context,
	name string,
	tenantName string,
) (*device.Device, error) {
	if c.Failure != nil {
		return nil, c.Failure
	}

	return c.changeDevice(x, "SetDeviceTenant", name, tenantName)
}
