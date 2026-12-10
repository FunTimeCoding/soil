package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/netbox/wireless_link"
)

func (c *Client) MustWirelessLinks(x context.Context) []*wireless_link.Link {
	result, e := c.WirelessLinks(x)
	errors.PanicOnError(e)

	return result
}
