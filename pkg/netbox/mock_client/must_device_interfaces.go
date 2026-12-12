package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/netbox/network"
)

func (c *Client) MustDeviceInterfaces(
	x context.Context,
	device int64,
) []*network.Interface {
	result, e := c.DeviceInterfaces(x, device)
	errors.PanicOnError(e)

	return result
}
