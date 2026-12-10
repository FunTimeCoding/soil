package mock_client

import (
	"context"
	"net"
)

func (c *Client) FindUnusedAddress(
	_ context.Context,
	_ *net.IPNet,
) (net.IP, error) {
	return nil, c.Failure
}
