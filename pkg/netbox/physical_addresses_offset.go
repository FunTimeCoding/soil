package netbox

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/constant"
	"github.com/funtimecoding/soil/pkg/netbox/generated/client"
	"github.com/funtimecoding/soil/pkg/netbox/refusal"
)

func (c *Client) physicalAddressesOffset(
	x context.Context,
	offset int32,
) ([]netbox.MACAddress, error) {
	result, _, e := c.client.DcimAPI.DcimMacAddressesList(x).Limit(
		constant.PageLimit,
	).Offset(
		offset,
	).Execute()

	if e != nil {
		return nil, refusal.Classify(e)
	}

	return result.Results, nil
}
