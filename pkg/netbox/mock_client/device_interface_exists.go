package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/device"
)

func (c *Client) DeviceInterfaceExists(
	_ context.Context,
	_ *device.Device,
	_ string,
) (bool, error) {
	return false, c.Failure
}
