package netbox

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"github.com/funtimecoding/soil/pkg/netbox/constant"
	"github.com/funtimecoding/soil/pkg/netbox/tunnel"
)

func (c *Client) Tunnel(
	x context.Context,
	n string,
) (*tunnel.Tunnel, error) {
	result, e := c.Tunnels(x)

	if e != nil {
		return nil, e
	}

	for _, t := range result {
		if t.Name == n {
			return t, nil
		}
	}

	return nil, not_found.New(constant.TunnelKind, n)
}
