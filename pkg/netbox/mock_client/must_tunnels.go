package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/netbox/tunnel"
)

func (c *Client) MustTunnels(x context.Context) []*tunnel.Tunnel {
	result, e := c.Tunnels(x)
	errors.PanicOnError(e)

	return result
}
