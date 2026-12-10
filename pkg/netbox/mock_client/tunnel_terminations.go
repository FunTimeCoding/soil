package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/tunnel_termination"
)

func (c *Client) TunnelTerminations(context.Context) ([]*tunnel_termination.Termination, error) {
	if c.Failure != nil {
		return nil, c.Failure
	}

	return c.tunnels, nil
}
