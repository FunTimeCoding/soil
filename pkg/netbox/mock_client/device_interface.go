package mock_client

import (
	"context"
	"fmt"
	"github.com/funtimecoding/soil/pkg/netbox/constant"
	"github.com/funtimecoding/soil/pkg/netbox/device"
	"github.com/funtimecoding/soil/pkg/netbox/name_match"
	"github.com/funtimecoding/soil/pkg/netbox/network"
)

func (c *Client) DeviceInterface(
	_ context.Context,
	d *device.Device,
	name string,
) (*network.Interface, error) {
	if c.Failure != nil {
		return nil, c.Failure
	}

	return name_match.Exact(
		c.interfaces[d.Identifier],
		name,
		func(v *network.Interface) string { return v.Name },
		fmt.Sprintf(
			constant.ScopedKindFormat,
			constant.InterfaceKind,
			constant.DeviceKind,
			d.Name,
		),
	)
}
