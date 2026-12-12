package netbox

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/validation"
	"github.com/funtimecoding/soil/pkg/netbox/device"
	"github.com/funtimecoding/soil/pkg/netbox/generated/client"
	"github.com/funtimecoding/soil/pkg/netbox/network"
	"github.com/funtimecoding/soil/pkg/netbox/refusal"
)

func (c *Client) SetInterfaceEthernetPower(
	x context.Context,
	d *device.Device,
	name string,
	mode string,
	kind string,
) (*network.Interface, error) {
	q := netbox.NewPatchedWritableInterfaceRequest()
	q.SetPoeModeNil()
	q.SetPoeTypeNil()

	if mode != "" {
		m, e := netbox.NewPatchedWritableInterfaceRequestPoeModeFromValue(mode)

		if e != nil {
			return nil, validation.New("ethernet power mode %s: %v", mode, e)
		}

		q.SetPoeMode(*m)
	}

	if kind != "" {
		k, e := netbox.NewPatchedWritableInterfaceRequestPoeTypeFromValue(kind)

		if e != nil {
			return nil, validation.New("ethernet power type %s: %v", kind, e)
		}

		q.SetPoeType(*k)
	}

	i, e := c.DeviceInterface(x, d, name)

	if e != nil {
		return nil, e
	}

	result, _, f := c.client.DcimAPI.DcimInterfacesPartialUpdate(
		x,
		i.Identifier,
	).PatchedWritableInterfaceRequest(*q).Execute()

	if f != nil {
		return nil, refusal.Classify(f)
	}

	return network.New(result), nil
}
