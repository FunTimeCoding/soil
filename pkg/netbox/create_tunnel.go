package netbox

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/generated/client"
	"github.com/funtimecoding/soil/pkg/netbox/refusal"
	"github.com/funtimecoding/soil/pkg/netbox/tunnel"
	"github.com/funtimecoding/soil/pkg/netbox/tunnel_group"
)

func (c *Client) CreateTunnel(
	x context.Context,
	name string,
	encapsulation string,
	group *tunnel_group.Group,
) (*tunnel.Tunnel, error) {
	q := netbox.NewWritableTunnelRequest(
		netbox.BulkTunnelRequestEncapsulation(encapsulation),
		name,
	)
	q.SetGroup(group.Identifier)
	q.SetStatus(netbox.BULKTUNNELREQUESTSTATUS_ACTIVE)
	result, _, e := c.client.VpnAPI.VpnTunnelsCreate(x).WritableTunnelRequest(
		*q,
	).Execute()

	if e != nil {
		return nil, refusal.Classify(e)
	}

	return tunnel.New(result), nil
}
