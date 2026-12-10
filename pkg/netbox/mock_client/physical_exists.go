package mock_client

import (
	"context"
	"net"
)

func (c *Client) PhysicalExists(
	_ context.Context,
	_ net.HardwareAddr,
) (bool, error) {
	return false, c.Failure
}
