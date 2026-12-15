package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	netboxConstant "github.com/funtimecoding/soil/pkg/netbox/constant"
	"github.com/funtimecoding/soil/pkg/tool/gonetboxd/generated/client"
)

func (c *Client) GetDevice(
	_ context.Context,
	name string,
) (client.Device, error) {
	if c.Failure != nil || len(c.DeviceList) == 0 {
		return client.Device{}, c.Failure
	}

	var names []string
	var found *client.Device

	for _, d := range c.DeviceList {
		names = append(names, d.Name)

		if d.Name == name {
			found = d
		}
	}

	if e := heldTwice(names, netboxConstant.DeviceKind, name); e != nil {
		return client.Device{}, e
	}

	if found == nil {
		return client.Device{}, not_found.New(netboxConstant.DeviceKind, name)
	}

	return *found, nil
}
