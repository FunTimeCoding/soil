package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/device"
	"maps"
)

func (c *Client) SetDeviceCustomFields(
	x context.Context,
	name string,
	fields map[string]any,
) (*device.Device, error) {
	if c.Failure != nil {
		return nil, c.Failure
	}

	d, e := c.Device(x, name)

	if e != nil {
		return nil, e
	}

	if d.CustomFields == nil {
		d.CustomFields = map[string]any{}
	}

	maps.Copy(d.CustomFields, fields)
	c.record("SetDeviceCustomFields", name)

	return d, nil
}
