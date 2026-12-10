package netbox

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/constant"
	"github.com/funtimecoding/soil/pkg/netbox/refusal"
	"github.com/funtimecoding/soil/pkg/netbox/virtual_chassis"
)

func (c *Client) VirtualChassis(x context.Context) ([]*virtual_chassis.Chassis, error) {
	result, _, e := c.client.DcimAPI.DcimVirtualChassisList(x).Limit(
		constant.PageLimit,
	).Execute()

	if e != nil {
		return nil, refusal.Classify(e)
	}

	return virtual_chassis.NewSlice(result.Results), nil
}
