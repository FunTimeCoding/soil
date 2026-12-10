package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/device"
)

func (c *Client) SetDeviceSite(
	x context.Context,
	name string,
	siteName string,
) (*device.Device, error) {
	if c.Failure != nil {
		return nil, c.Failure
	}

	s, e := c.Site(x, siteName)

	if e != nil {
		return nil, e
	}

	d, f := c.changeDevice(x, "SetDeviceSite", name, siteName)

	if f != nil {
		return nil, f
	}

	d.Site = s.Name

	return d, nil
}
