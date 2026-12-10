package netbox

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/device"
	"github.com/netbox-community/go-netbox/v4"
)

func (c *Client) SetDeviceLocation(
	x context.Context,
	name string,
	locationName string,
) (*device.Device, error) {
	d, e := c.Device(x, name)

	if e != nil {
		return nil, e
	}

	l, f := c.Location(x, locationName)

	if f != nil {
		return nil, f
	}

	q := netbox.NewPatchedWritableDeviceWithConfigContextRequest()
	q.SetLocation(
		netbox.DeviceWithConfigContextRequestLocation{Int32: &l.Identifier},
	)

	return c.updateDevice(x, d, q)
}
