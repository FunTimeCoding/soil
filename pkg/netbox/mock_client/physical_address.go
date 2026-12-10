package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/physical_address"
	"net"
)

func (c *Client) PhysicalAddress(
	_ context.Context,
	_ net.HardwareAddr,
) (*physical_address.Address, error) {
	return nil, c.Failure
}
