package netbox

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/refusal"
)

func (c *Client) DeleteService(
	x context.Context,
	identifier int64,
) error {
	_, e := c.client.IpamAPI.IpamServicesDestroy(x, identifier).Execute()

	return refusal.Classify(e)
}
