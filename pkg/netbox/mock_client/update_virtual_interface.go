package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/generated/client"
	"github.com/funtimecoding/soil/pkg/netbox/virtual_machine"
	"net"
)

func (c *Client) UpdateVirtualInterface(
	_ context.Context,
	_ *virtual_machine.Machine,
	_ string,
	_ net.HardwareAddr,
) (*netbox.VMInterface, error) {
	if c.Failure != nil {
		return nil, c.Failure
	}

	return nil, nil
}
