package mock_client

import (
	"context"
	"fmt"
	"github.com/funtimecoding/soil/pkg/netbox/constant"
	"github.com/funtimecoding/soil/pkg/netbox/device"
	"github.com/funtimecoding/soil/pkg/netbox/name_match"
	"github.com/funtimecoding/soil/pkg/netbox/power_outlet"
)

func (c *Client) DevicePowerOutlet(
	_ context.Context,
	d *device.Device,
	name string,
) (*power_outlet.Outlet, error) {
	if c.Failure != nil {
		return nil, c.Failure
	}

	return name_match.Exact(
		c.outlets[d.Identifier],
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
