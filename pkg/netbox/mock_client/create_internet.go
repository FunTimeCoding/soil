package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/generated/client"
	"net"
)

func (c *Client) CreateInternet(
	_ context.Context,
	_ string,
	_ int64,
	_ net.IP,
	_ net.IPMask,
) (*netbox.IPAddress, error) {
	return nil, c.Failure
}
