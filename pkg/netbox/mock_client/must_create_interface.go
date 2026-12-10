package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/netbox/device"
	"github.com/funtimecoding/soil/pkg/netbox/network"
	"github.com/netbox-community/go-netbox/v4"
)

func (c *Client) MustCreateInterface(
	x context.Context,
	d *device.Device,
	name string,
	t netbox.InterfaceTypeValue,
) *network.Interface {
	result, e := c.CreateInterface(x, d, name, t)
	errors.PanicOnError(e)

	return result
}
