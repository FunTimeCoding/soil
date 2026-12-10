package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/netbox/tunnel_group"
)

func (c *Client) MustTunnelGroups(x context.Context) []*tunnel_group.Group {
	result, e := c.TunnelGroups(x)
	errors.PanicOnError(e)

	return result
}
