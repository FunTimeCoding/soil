package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/internet_address"
)

func (c *Client) VirtualMachineAddresses(
	_ context.Context,
	machine string,
) ([]*internet_address.Address, error) {
	if c.Failure != nil {
		return nil, c.Failure
	}

	return c.addresses[machine], nil
}
