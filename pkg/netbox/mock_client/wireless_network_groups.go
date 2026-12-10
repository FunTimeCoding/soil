package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/wireless_network_group"
)

func (c *Client) WirelessNetworkGroups(context.Context) ([]*wireless_network_group.Group, error) {
	return nil, c.Failure
}
