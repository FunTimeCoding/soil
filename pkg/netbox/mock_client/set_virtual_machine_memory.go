package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/virtual_machine"
)

func (c *Client) SetVirtualMachineMemory(
	x context.Context,
	name string,
	memory int32,
) (*virtual_machine.Machine, error) {
	if c.Failure != nil {
		return nil, c.Failure
	}

	if e := c.failures.Caller(); e != nil {
		return nil, e
	}

	m, e := c.VirtualMachine(x, name)

	if e != nil {
		return nil, e
	}

	m.Raw.SetMemory(memory)

	return m, nil
}
