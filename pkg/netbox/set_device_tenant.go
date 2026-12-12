package netbox

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/device"
	"github.com/funtimecoding/soil/pkg/netbox/generated/client"
)

func (c *Client) SetDeviceTenant(
	x context.Context,
	name string,
	tenantName string,
) (*device.Device, error) {
	d, e := c.Device(x, name)

	if e != nil {
		return nil, e
	}

	n, f := c.Tenant(x, tenantName)

	if f != nil {
		return nil, f
	}

	q := netbox.NewPatchedWritableDeviceRequest()
	q.SetTenant(n.Identifier)

	return c.updateDevice(x, d, q)
}
