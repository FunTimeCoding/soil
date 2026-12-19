package netbox

import (
	"context"
	"fmt"
	"github.com/funtimecoding/soil/pkg/netbox/constant"
	"github.com/funtimecoding/soil/pkg/netbox/device"
	"github.com/funtimecoding/soil/pkg/netbox/name_match"
	"github.com/funtimecoding/soil/pkg/netbox/power_outlet"
	"github.com/funtimecoding/soil/pkg/netbox/refusal"
)

func (c *Client) DevicePowerOutlet(
	x context.Context,
	d *device.Device,
	name string,
) (*power_outlet.Outlet, error) {
	listed, _, e := c.client.DcimAPI.DcimPowerOutletsList(x).
		DeviceId([]int64{d.Identifier}).
		Name([]string{name}).
		Execute()

	if e != nil {
		return nil, refusal.Classify(e)
	}

	return name_match.Exact(
		power_outlet.NewSlice(listed.Results),
		name,
		func(v *power_outlet.Outlet) string { return v.Name },
		fmt.Sprintf(
			constant.ScopedKindFormat,
			constant.PowerOutletKind,
			constant.DeviceKind,
			d.Name,
		),
	)
}
