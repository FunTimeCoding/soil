package netbox

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/refusal"
	"github.com/funtimecoding/soil/pkg/netbox/tunnel_group"
)

func (c *Client) TunnelGroups(x context.Context) ([]*tunnel_group.Group, error) {
	result, _, e := c.client.VpnAPI.VpnTunnelGroupsList(x).Execute()

	if e != nil {
		return nil, refusal.Classify(e)
	}

	return tunnel_group.NewSlice(result.Results), nil
}
