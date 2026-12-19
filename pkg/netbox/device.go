package netbox

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/constant"
	"github.com/funtimecoding/soil/pkg/netbox/device"
	"github.com/funtimecoding/soil/pkg/netbox/name_match"
	"github.com/funtimecoding/soil/pkg/netbox/refusal"
)

func (c *Client) Device(
	x context.Context,
	n string,
) (*device.Device, error) {
	listed, _, e := c.client.DcimAPI.DcimDevicesList(x).
		Name([]string{n}).
		Execute()

	if e != nil {
		return nil, refusal.Classify(e)
	}

	return name_match.Exact(
		device.NewSlice(listed.Results),
		n,
		func(v *device.Device) string { return v.Name },
		constant.DeviceKind,
	)
}
