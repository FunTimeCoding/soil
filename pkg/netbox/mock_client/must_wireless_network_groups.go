package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/netbox/wireless_network_group"
)

func (c *Client) MustWirelessNetworkGroups(x context.Context) []*wireless_network_group.Group {
	result, e := c.WirelessNetworkGroups(x)
	errors.PanicOnError(e)

	return result
}
