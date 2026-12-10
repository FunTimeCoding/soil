package netbox

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"github.com/funtimecoding/soil/pkg/netbox/device"
	"github.com/funtimecoding/soil/pkg/netbox/network"
)

func (c *Client) DeviceInterface(
	x context.Context,
	d *device.Device,
	name string,
) (*network.Interface, error) {
	result, e := c.DeviceInterfaces(x, d.Identifier)

	if e != nil {
		return nil, e
	}

	for _, i := range result {
		if i.Name == name {
			return i, nil
		}
	}

	return nil, not_found.Format(
		"interface %s not found for device %s",
		name,
		d.Name,
	)
}
