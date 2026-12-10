package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/netbox/internet_address_range"
)

func (c *Client) MustInternetAddressRanges(x context.Context) []*internet_address_range.Range {
	result, e := c.InternetAddressRanges(x)
	errors.PanicOnError(e)

	return result
}
