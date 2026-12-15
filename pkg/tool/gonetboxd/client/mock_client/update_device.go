package mock_client

import (
	"context"
	netboxConstant "github.com/funtimecoding/soil/pkg/netbox/constant"
	"github.com/funtimecoding/soil/pkg/tool/gonetboxd/generated/client"
)

func (c *Client) UpdateDevice(
	_ context.Context,
	name string,
	body client.UpdateDeviceRequest,
) (client.Device, error) {
	if c.Failure != nil {
		return client.Device{}, c.Failure
	}

	var names []string

	for _, d := range c.DeviceList {
		names = append(names, d.Name)
	}

	if e := heldTwice(names, netboxConstant.DeviceKind, name); e != nil {
		return client.Device{}, e
	}

	if c.Updated == nil {
		c.Updated = map[string]client.UpdateDeviceRequest{}
	}

	c.Updated[name] = body

	return client.Device{}, nil
}
