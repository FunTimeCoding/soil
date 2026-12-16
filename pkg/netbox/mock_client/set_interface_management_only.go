package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/device"
	"github.com/funtimecoding/soil/pkg/netbox/network"
)

func (c *Client) SetInterfaceManagementOnly(
	x context.Context,
	d *device.Device,
	name string,
	only bool,
) (*network.Interface, error) {
	if c.Failure != nil {
		return nil, c.Failure
	}

	i, e := c.DeviceInterface(x, d, name)

	if e != nil {
		return nil, e
	}

	i.ManagementOnly = only
	c.record("SetInterfaceManagementOnly", d.Name, name)

	return i, nil
}
