package netbox

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/ambiguous"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"github.com/funtimecoding/soil/pkg/netbox/constant"
	"github.com/funtimecoding/soil/pkg/netbox/device"
	"github.com/funtimecoding/soil/pkg/netbox/refusal"
)

func (c *Client) Device(
	x context.Context,
	n string,
) (*device.Device, error) {
	listed, _, e := c.client.DcimAPI.DcimDevicesList(x).Name(
		[]string{n},
	).Execute()

	if e != nil {
		return nil, refusal.Classify(e)
	}

	result := device.NewSlice(listed.Results)
	var exact []*device.Device

	for _, r := range result {
		if r.Name == n {
			exact = append(exact, r)
		}
	}

	switch len(exact) {
	case 0:
		return nil, not_found.New(constant.DeviceKind, n)
	case 1:
		return exact[0], nil
	}

	return nil, ambiguous.Format(
		constant.HeldTwiceFormat,
		constant.DeviceKind,
		n,
	)
}
