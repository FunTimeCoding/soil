package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/interface_list"
	"github.com/funtimecoding/soil/pkg/netbox/virtual_machine"
)

func (c *Client) VirtualMachineInterfaces(
	_ context.Context,
	_ *virtual_machine.Machine,
) (interface_list.List, error) {
	if c.Failure != nil {
		return nil, c.Failure
	}

	return nil, nil
}
