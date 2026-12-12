package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/generated/client"
	"github.com/funtimecoding/soil/pkg/netbox/virtual_machine"
)

func (c *Client) VirtualMachineInterface(
	_ context.Context,
	_ *virtual_machine.Machine,
	_ string,
) (*netbox.VMInterface, error) {
	if c.Failure != nil {
		return nil, c.Failure
	}

	return nil, nil
}
