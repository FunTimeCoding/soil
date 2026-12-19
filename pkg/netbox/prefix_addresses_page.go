package netbox

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/generated/client"
	"github.com/funtimecoding/soil/pkg/netbox/refusal"
)

func (c *Client) prefixAddressesPage(
	x context.Context,
	prefix string,
	limit int32,
	offset int32,
) ([]netbox.IPAddress, bool, error) {
	result, _, e := c.client.IpamAPI.IpamIpAddressesList(x).
		Parent([]string{prefix}).
		Limit(limit).
		Offset(offset).
		Execute()

	if e != nil {
		return nil, false, refusal.Classify(e)
	}

	return result.Results, result.Next.Get() != nil, nil
}
