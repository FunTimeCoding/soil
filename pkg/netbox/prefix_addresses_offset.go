package netbox

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/constant"
	"github.com/funtimecoding/soil/pkg/netbox/generated/client"
	"github.com/funtimecoding/soil/pkg/netbox/refusal"
)

func (c *Client) prefixAddressesOffset(
	x context.Context,
	prefix string,
	offset int32,
) ([]netbox.IPAddress, error) {
	result, _, e := c.client.IpamAPI.IpamIpAddressesList(x).Parent(
		[]string{prefix},
	).Limit(
		constant.PageLimit,
	).Offset(
		offset,
	).Execute()

	if e != nil {
		return nil, refusal.Classify(e)
	}

	return result.Results, nil
}
