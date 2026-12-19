package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/internet_address_list"
)

func (c *Client) InternetAddresses(context.Context) (internet_address_list.List, error) {
	return nil, c.Failure
}
