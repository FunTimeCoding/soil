package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/internet_address_list"
)

func (c *Client) DeviceAddresses(
	_ context.Context,
	device string,
) (internet_address_list.List, error) {
	if c.Failure != nil {
		return nil, c.Failure
	}

	return c.addresses[device], nil
}
