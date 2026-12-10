package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/internet_address_range"
)

func (c *Client) InternetAddressRanges(context.Context) ([]*internet_address_range.Range, error) {
	if c.Failure != nil {
		return nil, c.Failure
	}

	return nil, nil
}
