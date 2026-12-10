package netbox

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/device"
	"github.com/netbox-community/go-netbox/v4"
)

func (c *Client) SetDeviceRole(
	x context.Context,
	name string,
	roleName string,
) (*device.Device, error) {
	d, e := c.Device(x, name)

	if e != nil {
		return nil, e
	}

	r, f := c.DeviceRole(x, roleName)

	if f != nil {
		return nil, f
	}

	q := netbox.NewPatchedWritableDeviceWithConfigContextRequest()
	q.SetRole(netbox.DeviceWithConfigContextRequestRole{Int32: &r.Identifier})

	return c.updateDevice(x, d, q)
}
