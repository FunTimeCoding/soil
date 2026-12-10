package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/network"
	"github.com/funtimecoding/soil/pkg/netbox/physical_address"
)

func (c *Client) AssignPhysicalToInterface(
	_ context.Context,
	_ *physical_address.Address,
	_ *network.Interface,
) (*physical_address.Address, error) {
	return nil, c.Failure
}
