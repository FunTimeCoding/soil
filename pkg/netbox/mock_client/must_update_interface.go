package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/netbox/device"
	"github.com/funtimecoding/soil/pkg/netbox/generated/client"
	"github.com/funtimecoding/soil/pkg/netbox/network"
	"net"
)

func (c *Client) MustUpdateInterface(
	x context.Context,
	d *device.Device,
	name string,
	t netbox.BulkInterfaceRequestType,
	h net.HardwareAddr,
) *network.Interface {
	result, e := c.UpdateInterface(x, d, name, t, h)
	errors.PanicOnError(e)

	return result
}
