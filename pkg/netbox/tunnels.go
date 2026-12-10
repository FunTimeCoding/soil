package netbox

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/refusal"
	"github.com/funtimecoding/soil/pkg/netbox/tunnel"
)

func (c *Client) Tunnels(x context.Context) ([]*tunnel.Tunnel, error) {
	result, _, e := c.client.VpnAPI.VpnTunnelsList(x).Execute()

	if e != nil {
		return nil, refusal.Classify(e)
	}

	return tunnel.NewSlice(result.Results), nil
}
