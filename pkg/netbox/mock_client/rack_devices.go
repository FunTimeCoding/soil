package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/device"
)

func (c *Client) RackDevices(
	_ context.Context,
	_ int64,
) ([]*device.Device, error) {
	return nil, c.Failure
}
