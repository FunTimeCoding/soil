package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/netbox/interface_list"
)

func (c *Client) MustDeviceInterfaces(
	x context.Context,
	device int64,
) interface_list.List {
	result, e := c.DeviceInterfaces(x, device)
	errors.PanicOnError(e)

	return result
}
