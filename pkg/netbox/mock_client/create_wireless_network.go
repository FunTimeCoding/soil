package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/wireless_network"
)

func (c *Client) CreateWirelessNetwork(
	_ context.Context,
	_ string,
) (*wireless_network.Network, error) {
	if c.Failure != nil {
		return nil, c.Failure
	}

	return nil, nil
}
