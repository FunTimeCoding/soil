package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/internet_address"
)

func (c *Client) DeviceAddresses(
	_ context.Context,
	device string,
) ([]*internet_address.Address, error) {
	if c.Failure != nil {
		return nil, c.Failure
	}

	return c.addresses[device], nil
}
