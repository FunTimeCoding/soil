package netbox

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/device"
	"github.com/netbox-community/go-netbox/v4"
)

func (c *Client) RenameDevice(
	x context.Context,
	name string,
	newName string,
) (*device.Device, error) {
	d, e := c.Device(x, name)

	if e != nil {
		return nil, e
	}

	q := netbox.NewPatchedWritableDeviceWithConfigContextRequest()
	q.SetName(newName)

	return c.updateDevice(x, d, q)
}
