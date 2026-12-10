package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/wireless_link"
)

func (c *Client) WirelessLinks(context.Context) ([]*wireless_link.Link, error) {
	return nil, c.Failure
}
