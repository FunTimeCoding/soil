package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/internet_address"
)

func (c *Client) InterfaceAddresses(
	_ context.Context,
	_ int64,
) ([]*internet_address.Address, error) {
	return nil, c.Failure
}
