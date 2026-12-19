package netbox

import (
	"context"
	"fmt"
	"github.com/funtimecoding/soil/pkg/netbox/constant"
	"github.com/funtimecoding/soil/pkg/netbox/device"
	"github.com/funtimecoding/soil/pkg/netbox/name_match"
	"github.com/funtimecoding/soil/pkg/netbox/network"
	"github.com/funtimecoding/soil/pkg/netbox/refusal"
)

func (c *Client) DeviceInterface(
	x context.Context,
	d *device.Device,
	name string,
) (*network.Interface, error) {
	listed, _, e := c.client.DcimAPI.DcimInterfacesList(x).
		DeviceId([]int64{d.Identifier}).
		Name([]string{name}).
		Execute()

	if e != nil {
		return nil, refusal.Classify(e)
	}

	return name_match.Exact(
		network.NewSlice(listed.Results),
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
