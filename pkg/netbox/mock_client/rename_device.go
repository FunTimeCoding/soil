package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"github.com/funtimecoding/soil/pkg/netbox/constant"
	"github.com/funtimecoding/soil/pkg/netbox/device"
)

func (c *Client) RenameDevice(
	_ context.Context,
	name string,
	newName string,
) (*device.Device, error) {
	if c.Failure != nil {
		return nil, c.Failure
	}

	for i, d := range c.devices {
		if d.Name != name {
			continue
		}

		c.record("RenameDevice", name, newName)
		d.Raw.SetName(newName)
		c.devices[i] = device.New(d.Raw)

		return c.devices[i], nil
	}

	return nil, not_found.New(constant.DeviceKind, name)
}
