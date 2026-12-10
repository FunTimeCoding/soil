package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/device"
)

func (c *Client) SetDeviceLocation(
	x context.Context,
	name string,
	locationName string,
) (*device.Device, error) {
	if c.Failure != nil {
		return nil, c.Failure
	}

	return c.changeDevice(x, "SetDeviceLocation", name, locationName)
}
