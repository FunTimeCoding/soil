package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/device"
)

func (c *Client) changeDevice(
	x context.Context,
	method string,
	name string,
	value string,
) (*device.Device, error) {
	d, e := c.Device(x, name)

	if e != nil {
		return nil, e
	}

	c.record(method, name, value)

	return d, nil
}
