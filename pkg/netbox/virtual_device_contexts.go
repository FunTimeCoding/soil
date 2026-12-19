package netbox

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/generated/client"
	"github.com/funtimecoding/soil/pkg/netbox/refusal"
	"github.com/funtimecoding/soil/pkg/netbox/virtual_device_context"
)

func (c *Client) VirtualDeviceContexts(x context.Context) ([]*virtual_device_context.Context, error) {
	rows, e := everyPage(
		func(limit int32, offset int32) ([]netbox.VirtualDeviceContext, bool, error) {
			result, _, f := c.client.DcimAPI.DcimVirtualDeviceContextsList(x).
				Limit(limit).
				Offset(offset).
				Execute()

			if f != nil {
				return nil, false, refusal.Classify(f)
			}

			return result.Results, result.Next.Get() != nil, nil
		},
	)

	if e != nil {
		return nil, e
	}

	return virtual_device_context.NewSlice(rows), nil
}
