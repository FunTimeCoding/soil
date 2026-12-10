package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/physical_address"
)

func (c *Client) PhysicalAddresses(context.Context) ([]*physical_address.Address, error) {
	if c.Failure != nil {
		return nil, c.Failure
	}

	return nil, nil
}
