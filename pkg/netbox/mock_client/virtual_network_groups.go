package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/virtual_network_group"
)

func (c *Client) VirtualNetworkGroups(context.Context) ([]*virtual_network_group.Group, error) {
	return nil, c.Failure
}
