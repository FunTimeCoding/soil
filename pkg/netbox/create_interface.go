package netbox

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/device"
	"github.com/funtimecoding/soil/pkg/netbox/generated/client"
	"github.com/funtimecoding/soil/pkg/netbox/network"
	"github.com/funtimecoding/soil/pkg/netbox/refusal"
)

func (c *Client) CreateInterface(
	x context.Context,
	d *device.Device,
	name string,
	t netbox.BulkInterfaceRequestType,
) (*network.Interface, error) {
	q := netbox.NewWritableInterfaceRequest(d.Identifier, name, t)
	result, _, e := c.client.DcimAPI.DcimInterfacesCreate(x).WritableInterfaceRequest(
		*q,
	).Execute()

	if e != nil {
		return nil, refusal.Classify(e)
	}

	return network.New(result), nil
}
