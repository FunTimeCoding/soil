package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/device"
	"github.com/funtimecoding/soil/pkg/netbox/generated/client"
	"github.com/funtimecoding/soil/pkg/netbox/network"
)

func (c *Client) CreateInterface(
	_ context.Context,
	d *device.Device,
	name string,
	t netbox.BulkInterfaceRequestType,
) (*network.Interface, error) {
	if c.Failure != nil {
		return nil, c.Failure
	}

	result := c.SeedInterface(d, name)
	result.Type = t

	return result, nil
}
