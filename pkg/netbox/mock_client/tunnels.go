package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/tunnel"
)

func (c *Client) Tunnels(context.Context) ([]*tunnel.Tunnel, error) {
	if c.Failure != nil {
		return nil, c.Failure
	}

	return nil, nil
}
