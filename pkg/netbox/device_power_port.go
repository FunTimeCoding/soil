package netbox

import (
	"context"
	"fmt"
	"github.com/funtimecoding/soil/pkg/netbox/constant"
	"github.com/funtimecoding/soil/pkg/netbox/device"
	"github.com/funtimecoding/soil/pkg/netbox/name_match"
	"github.com/funtimecoding/soil/pkg/netbox/power_port"
	"github.com/funtimecoding/soil/pkg/netbox/refusal"
)

func (c *Client) DevicePowerPort(
	x context.Context,
	d *device.Device,
	name string,
) (*power_port.Port, error) {
	listed, _, e := c.client.DcimAPI.DcimPowerPortsList(x).
		DeviceId([]int64{d.Identifier}).
		Name([]string{name}).
		Execute()

	if e != nil {
		return nil, refusal.Classify(e)
	}

	return name_match.Exact(
		power_port.NewSlice(listed.Results),
		name,
		func(v *power_port.Port) string { return v.Name },
		fmt.Sprintf(
			constant.ScopedKindFormat,
			constant.PowerPortKind,
			constant.DeviceKind,
			d.Name,
		),
	)
}
