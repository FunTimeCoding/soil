package netbox

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/refusal"
	"github.com/funtimecoding/soil/pkg/netbox/wireless_link"
)

func (c *Client) WirelessLinks(x context.Context) ([]*wireless_link.Link, error) {
	result, _, e := c.client.WirelessAPI.WirelessWirelessLinksList(x).Execute()

	if e != nil {
		return nil, refusal.Classify(e)
	}

	return wireless_link.NewSlice(result.Results), nil
}
