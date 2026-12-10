package netbox

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/refusal"
)

func (c *Client) DeleteInternet(
	x context.Context,
	identifier int32,
) error {
	_, e := c.client.IpamAPI.IpamIpAddressesDestroy(x, identifier).Execute()

	return refusal.Classify(e)
}
