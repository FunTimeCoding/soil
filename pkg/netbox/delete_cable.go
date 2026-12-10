package netbox

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/refusal"
)

func (c *Client) DeleteCable(
	x context.Context,
	identifier int32,
) error {
	_, e := c.client.DcimAPI.DcimCablesDestroy(x, identifier).Execute()

	return refusal.Classify(e)
}
