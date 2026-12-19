package mock_client

import (
	"context"
	"fmt"
	"github.com/funtimecoding/soil/pkg/netbox/constant"
	"github.com/funtimecoding/soil/pkg/netbox/device"
	"github.com/funtimecoding/soil/pkg/netbox/name_match"
	"github.com/funtimecoding/soil/pkg/netbox/power_port"
)

func (c *Client) DevicePowerPort(
	_ context.Context,
	d *device.Device,
	name string,
) (*power_port.Port, error) {
	if c.Failure != nil {
		return nil, c.Failure
	}

	return name_match.Exact(
		c.ports[d.Identifier],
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
