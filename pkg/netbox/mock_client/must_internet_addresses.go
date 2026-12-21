package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/netbox/internet_address"
)

func (c *Client) MustInternetAddresses(x context.Context) []*internet_address.Address {
	result, e := c.InternetAddresses(x)
	errors.Panic(e)

	return result
}
