package netbox

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/device"
	"github.com/funtimecoding/soil/pkg/netbox/generated/client"
	"github.com/funtimecoding/soil/pkg/netbox/network"
	"github.com/funtimecoding/soil/pkg/netbox/refusal"
)

func (c *Client) SetInterfaceManagementOnly(
	x context.Context,
	d *device.Device,
	name string,
	only bool,
) (*network.Interface, error) {
	i, e := c.DeviceInterface(x, d, name)

	if e != nil {
		return nil, e
	}

	q := netbox.NewPatchedWritableInterfaceRequest()
	q.SetMgmtOnly(only)
	result, _, f := c.client.DcimAPI.DcimInterfacesPartialUpdate(
		x,
		i.Identifier,
	).PatchedWritableInterfaceRequest(*q).Execute()

	if f != nil {
		return nil, refusal.Classify(f)
	}

	return network.New(result), nil
}
