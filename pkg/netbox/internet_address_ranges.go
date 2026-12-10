package netbox

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/constant"
	"github.com/funtimecoding/soil/pkg/netbox/internet_address_range"
	"github.com/funtimecoding/soil/pkg/netbox/refusal"
)

func (c *Client) InternetAddressRanges(x context.Context) ([]*internet_address_range.Range, error) {
	result, _, e := c.client.IpamAPI.IpamIpRangesList(x).Limit(
		constant.PageLimit,
	).Execute()

	if e != nil {
		return nil, refusal.Classify(e)
	}

	return internet_address_range.NewSlice(result.Results), nil
}
