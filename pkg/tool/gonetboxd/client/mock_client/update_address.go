package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/gonetboxd/generated/client"
)

func (c *Client) UpdateAddress(
	_ context.Context,
	identifier int64,
	body client.UpdateAddressRequest,
) (client.Address, error) {
	if c.Failure != nil {
		return client.Address{}, c.Failure
	}

	if c.UpdatedAddresses == nil {
		c.UpdatedAddresses = map[int64]client.UpdateAddressRequest{}
	}

	c.UpdatedAddresses[identifier] = body

	return client.Address{Identifier: identifier}, nil
}
