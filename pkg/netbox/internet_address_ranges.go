package netbox

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/generated/client"
	"github.com/funtimecoding/soil/pkg/netbox/internet_address_range"
	"github.com/funtimecoding/soil/pkg/netbox/refusal"
)

func (c *Client) InternetAddressRanges(x context.Context) ([]*internet_address_range.Range, error) {
	rows, e := everyPage(
		func(limit int32, offset int32) ([]netbox.IPRange, bool, error) {
			result, _, f := c.client.IpamAPI.IpamIpRangesList(x).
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

	return internet_address_range.NewSlice(rows), nil
}
