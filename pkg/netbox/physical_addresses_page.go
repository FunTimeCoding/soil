package netbox

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/generated/client"
	"github.com/funtimecoding/soil/pkg/netbox/refusal"
)

func (c *Client) physicalAddressesPage(
	x context.Context,
	limit int32,
	offset int32,
) ([]netbox.MACAddress, bool, error) {
	result, _, e := c.client.DcimAPI.DcimMacAddressesList(x).
		Limit(limit).
		Offset(offset).
		Execute()

	if e != nil {
		return nil, false, refusal.Classify(e)
	}

	return result.Results, result.Next.Get() != nil, nil
}
