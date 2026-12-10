package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/tunnel"
	"github.com/funtimecoding/soil/pkg/netbox/tunnel_termination"
)

func (c *Client) CreateTunnelTermination(
	_ context.Context,
	_ *tunnel.Tunnel,
	_ string,
	_ int64,
	_ string,
) (*tunnel_termination.Termination, error) {
	if c.Failure != nil {
		return nil, c.Failure
	}

	return nil, nil
}
