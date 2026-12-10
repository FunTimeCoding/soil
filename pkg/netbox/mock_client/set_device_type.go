package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/device"
)

func (c *Client) SetDeviceType(
	x context.Context,
	name string,
	model string,
) (*device.Device, error) {
	if c.Failure != nil {
		return nil, c.Failure
	}

	t, e := c.DeviceType(x, model)

	if e != nil {
		return nil, e
	}

	d, f := c.changeDevice(x, "SetDeviceType", name, model)

	if f != nil {
		return nil, f
	}

	d.Type = t.Model

	return d, nil
}
