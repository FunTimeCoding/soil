package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/device"
)

func (c *Client) SetDevicePrimaryAddress(
	x context.Context,
	name string,
	address string,
) (*device.Device, error) {
	if c.Failure != nil {
		return nil, c.Failure
	}

	return c.changeDevice(x, "SetDevicePrimaryAddress", name, address)
}
