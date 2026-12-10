package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"github.com/funtimecoding/soil/pkg/netbox/constant"
	"github.com/funtimecoding/soil/pkg/netbox/virtual_machine"
)

func (c *Client) VirtualMachine(
	_ context.Context,
	n string,
) (*virtual_machine.Machine, error) {
	if c.Failure != nil {
		return nil, c.Failure
	}

	for _, m := range c.machines {
		if m.Name == n {
			return m, nil
		}
	}

	return nil, not_found.New(constant.VirtualMachineKind, n)
}
