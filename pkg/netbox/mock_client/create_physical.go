package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/physical_address"
	"net"
)

func (c *Client) CreatePhysical(
	_ context.Context,
	_ net.HardwareAddr,
	_ string,
) (*physical_address.Address, error) {
	return nil, c.Failure
}
