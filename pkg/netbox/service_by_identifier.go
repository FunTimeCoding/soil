package netbox

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/refusal"
	"github.com/funtimecoding/soil/pkg/netbox/service"
)

func (c *Client) ServiceByIdentifier(
	x context.Context,
	identifier int64,
) (*service.Service, error) {
	result, _, e := c.client.IpamAPI.IpamServicesRetrieve(
		x,
		identifier,
	).Execute()

	if e != nil {
		return nil, refusal.Classify(e)
	}

	return service.New(result), nil
}
