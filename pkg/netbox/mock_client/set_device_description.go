package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/device"
)

func (c *Client) SetDeviceDescription(
	x context.Context,
	name string,
	description string,
) (*device.Device, error) {
	if c.Failure != nil {
		return nil, c.Failure
	}

	return c.changeDevice(x, "SetDeviceDescription", name, description)
}
