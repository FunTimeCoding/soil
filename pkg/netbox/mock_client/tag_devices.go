package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/device"
)

func (c *Client) TagDevices(
	_ context.Context,
	_ string,
) ([]*device.Device, error) {
	return nil, c.Failure
}
