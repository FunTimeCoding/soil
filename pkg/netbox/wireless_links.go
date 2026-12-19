package netbox

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/generated/client"
	"github.com/funtimecoding/soil/pkg/netbox/refusal"
	"github.com/funtimecoding/soil/pkg/netbox/wireless_link"
)

func (c *Client) WirelessLinks(x context.Context) ([]*wireless_link.Link, error) {
	rows, e := everyPage(
		func(limit int32, offset int32) ([]netbox.WirelessLink, bool, error) {
			result, _, f := c.client.WirelessAPI.WirelessWirelessLinksList(x).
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

	return wireless_link.NewSlice(rows), nil
}
