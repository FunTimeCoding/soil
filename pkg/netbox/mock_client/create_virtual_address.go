package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/internet_address"
)

func (c *Client) CreateVirtualAddress(
	_ context.Context,
	_ int64,
	_ string,
	_ string,
	_ string,
) (*internet_address.Address, error) {
	if c.Failure != nil {
		return nil, c.Failure
	}

	return nil, nil
}
