package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/device"
)

func (c *Client) SetDeviceRole(
	x context.Context,
	name string,
	roleName string,
) (*device.Device, error) {
	if c.Failure != nil {
		return nil, c.Failure
	}

	r, e := c.DeviceRole(x, roleName)

	if e != nil {
		return nil, e
	}

	d, f := c.changeDevice(x, "SetDeviceRole", name, roleName)

	if f != nil {
		return nil, f
	}

	d.Role = r.Name

	return d, nil
}
