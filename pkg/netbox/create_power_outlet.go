package netbox

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/device"
	"github.com/funtimecoding/soil/pkg/netbox/generated/client"
	"github.com/funtimecoding/soil/pkg/netbox/power_outlet"
	"github.com/funtimecoding/soil/pkg/netbox/refusal"
)

func (c *Client) CreatePowerOutlet(
	x context.Context,
	d *device.Device,
	name string,
) (*power_outlet.Outlet, error) {
	q := netbox.NewWritablePowerOutletRequest(d.Identifier, name)
	result, _, e := c.client.DcimAPI.DcimPowerOutletsCreate(x).WritablePowerOutletRequest(
		*q,
	).Execute()

	if e != nil {
		return nil, refusal.Classify(e)
	}

	return power_outlet.New(result), nil
}
