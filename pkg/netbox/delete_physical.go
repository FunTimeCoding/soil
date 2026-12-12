package netbox

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/refusal"
)

func (c *Client) DeletePhysical(
	x context.Context,
	identifier int64,
) error {
	_, e := c.client.DcimAPI.DcimMacAddressesDestroy(x, identifier).Execute()

	return refusal.Classify(e)
}
