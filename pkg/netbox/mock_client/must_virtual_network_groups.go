package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/netbox/virtual_network_group"
)

func (c *Client) MustVirtualNetworkGroups(x context.Context) []*virtual_network_group.Group {
	result, e := c.VirtualNetworkGroups(x)
	errors.PanicOnError(e)

	return result
}
