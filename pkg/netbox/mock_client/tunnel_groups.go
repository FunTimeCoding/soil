package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/tunnel_group"
)

func (c *Client) TunnelGroups(context.Context) ([]*tunnel_group.Group, error) {
	if c.Failure != nil {
		return nil, c.Failure
	}

	return nil, nil
}
