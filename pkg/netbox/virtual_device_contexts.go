package netbox

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/constant"
	"github.com/funtimecoding/soil/pkg/netbox/refusal"
	"github.com/funtimecoding/soil/pkg/netbox/virtual_device_context"
)

func (c *Client) VirtualDeviceContexts(x context.Context) ([]*virtual_device_context.Context, error) {
	result, _, e := c.client.DcimAPI.DcimVirtualDeviceContextsList(x).Limit(
		constant.PageLimit,
	).Execute()

	if e != nil {
		return nil, refusal.Classify(e)
	}

	return virtual_device_context.NewSlice(result.Results), nil
}
