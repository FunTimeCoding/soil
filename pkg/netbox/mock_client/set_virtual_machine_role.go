package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/virtual_machine"
)

func (c *Client) SetVirtualMachineRole(
	x context.Context,
	name string,
	roleName string,
) (*virtual_machine.Machine, error) {
	if c.Failure != nil {
		return nil, c.Failure
	}

	return c.changeMachine(x, "SetVirtualMachineRole", name, roleName)
}
