package netbox

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/generated/client"
	"github.com/funtimecoding/soil/pkg/netbox/refusal"
	"github.com/funtimecoding/soil/pkg/netbox/tunnel_group"
)

func (c *Client) CreateTunnelGroup(
	x context.Context,
	name string,
) (*tunnel_group.Group, error) {
	q := netbox.NewTunnelGroupRequest(name, slug(name))
	result, _, e := c.client.VpnAPI.VpnTunnelGroupsCreate(x).TunnelGroupRequest(
		*q,
	).Execute()

	if e != nil {
		return nil, refusal.Classify(e)
	}

	return tunnel_group.New(result), nil
}
