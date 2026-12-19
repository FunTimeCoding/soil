package netbox

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/generated/client"
	"github.com/funtimecoding/soil/pkg/netbox/refusal"
	"github.com/funtimecoding/soil/pkg/netbox/tunnel"
)

func (c *Client) Tunnels(x context.Context) ([]*tunnel.Tunnel, error) {
	rows, e := everyPage(
		func(limit int32, offset int32) ([]netbox.Tunnel, bool, error) {
			result, _, f := c.client.VpnAPI.VpnTunnelsList(x).
				Limit(limit).
				Offset(offset).
				Execute()

			if f != nil {
				return nil, false, refusal.Classify(f)
			}

			return result.Results, result.Next.Get() != nil, nil
		},
	)

	if e != nil {
		return nil, e
	}

	return tunnel.NewSlice(rows), nil
}
