package netbox

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/refusal"
)

func (c *Client) DeleteInterface(
	x context.Context,
	identifier int64,
) error {
	_, e := c.client.DcimAPI.DcimInterfacesDestroy(x, identifier).Execute()

	return refusal.Classify(e)
}
