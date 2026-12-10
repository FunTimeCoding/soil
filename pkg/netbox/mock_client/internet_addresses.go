package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/internet_address"
)

func (c *Client) InternetAddresses(context.Context) ([]*internet_address.Address, error) {
	return nil, c.Failure
}
