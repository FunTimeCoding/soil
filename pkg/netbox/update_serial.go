package netbox

import (
	"context"
	"github.com/funtimecoding/soil/pkg/console"
	"github.com/funtimecoding/soil/pkg/netbox/device"
)

func (c *Client) UpdateSerial(
	x context.Context,
	device string,
	serial string,
) (*device.Device, error) {
	d, e := c.Device(x, device)

	if e != nil {
		return nil, e
	}

	if c.verbose {
		console.Format("set serial device: %+v\n", d)
		console.Format("set serial raw device: %+v\n", d.Raw)
	}

	d.Serial = serial

	return c.updateDevice(x, d, devicePatch(d))
}
