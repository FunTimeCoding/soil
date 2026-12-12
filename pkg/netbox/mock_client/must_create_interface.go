package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/netbox/device"
	"github.com/funtimecoding/soil/pkg/netbox/generated/client"
	"github.com/funtimecoding/soil/pkg/netbox/network"
)

func (c *Client) MustCreateInterface(
	x context.Context,
	d *device.Device,
	name string,
	t netbox.BulkInterfaceRequestType,
) *network.Interface {
	result, e := c.CreateInterface(x, d, name, t)
	errors.PanicOnError(e)

	return result
}
