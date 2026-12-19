package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/constant"
	"github.com/funtimecoding/soil/pkg/netbox/device"
	"github.com/funtimecoding/soil/pkg/netbox/name_match"
)

func (c *Client) Device(
	_ context.Context,
	n string,
) (*device.Device, error) {
	if c.Failure != nil {
		return nil, c.Failure
	}

	return name_match.Exact(
		c.devices,
		n,
		func(v *device.Device) string { return v.Name },
		constant.DeviceKind,
	)
}
