package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"github.com/funtimecoding/soil/pkg/netbox/device"
	"github.com/funtimecoding/soil/pkg/netbox/network"
)

func (c *Client) DeviceInterface(
	_ context.Context,
	d *device.Device,
	name string,
) (*network.Interface, error) {
	if c.Failure != nil {
		return nil, c.Failure
	}

	for _, i := range c.interfaces[d.Identifier] {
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
