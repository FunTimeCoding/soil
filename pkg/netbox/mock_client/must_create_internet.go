package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/netbox/generated/client"
	"net"
)

func (c *Client) MustCreateInternet(
	x context.Context,
	objectType string,
	objectIdentifier int64,
	i net.IP,
	m net.IPMask,
) *netbox.IPAddress {
	result, e := c.CreateInternet(x, objectType, objectIdentifier, i, m)
	errors.PanicOnError(e)

	return result
}
