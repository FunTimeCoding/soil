package netbox

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/constant"
	"github.com/funtimecoding/soil/pkg/netbox/internet_address"
	"github.com/funtimecoding/soil/pkg/netbox/refusal"
)

func (c *Client) InterfaceAddresses(
	x context.Context,
	interfaceIdentifier int64,
) ([]*internet_address.Address, error) {
	result, _, e := c.client.IpamAPI.IpamIpAddressesList(x).Limit(
		constant.PageLimit,
	).InterfaceId(
		[]int64{interfaceIdentifier},
	).Execute()

	if e != nil {
		return nil, refusal.Classify(e)
	}

	return internet_address.NewSlice(result.Results), nil
}
