package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/virtual_machine"
)

func (c *Client) VirtualMachines(context.Context) ([]*virtual_machine.Machine, error) {
	if c.Failure != nil {
		return nil, c.Failure
	}

	return c.machines, nil
}
