package netbox

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/generated/client"
	"github.com/funtimecoding/soil/pkg/netbox/network"
	"github.com/funtimecoding/soil/pkg/netbox/refusal"
)

func (c *Client) createInterfaceWriteable(
	x context.Context,
	q *netbox.WritableInterfaceRequest,
) (*network.Interface, error) {
	result, _, e := c.client.DcimAPI.DcimInterfacesCreate(x).WritableInterfaceRequest(
		*q,
	).Execute()

	if e != nil {
		return nil, refusal.Classify(e)
	}

	return network.New(result), nil
}
