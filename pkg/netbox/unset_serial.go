package netbox

import (
	"context"
	"github.com/funtimecoding/soil/pkg/console"
	"github.com/funtimecoding/soil/pkg/netbox/device"
	"github.com/netbox-community/go-netbox/v4"
)

func (c *Client) UnsetSerial(
	x context.Context,
	device string,
) (*device.Device, error) {
	d, e := c.Device(x, device)

	if e != nil {
		return nil, e
	}

	if c.verbose {
		console.Format("set serial device: %+v\n", d)
		console.Format("set serial raw device: %+v\n", d.Raw)
	}

	w := netbox.NewPatchedWritableDeviceWithConfigContextRequest()
	w.SetName(d.Name)
	w.SetSerial("")

	return c.updateDevice(x, d, w)
}
