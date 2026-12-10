package netbox

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"github.com/funtimecoding/soil/pkg/netbox/constant"
	"github.com/funtimecoding/soil/pkg/netbox/virtual_machine"
)

func (c *Client) VirtualMachine(
	x context.Context,
	n string,
) (*virtual_machine.Machine, error) {
	result, e := c.VirtualMachines(x)

	if e != nil {
		return nil, e
	}

	for _, m := range result {
		if m.Name == n {
			return m, nil
		}
	}

	return nil, not_found.New(constant.VirtualMachineKind, n)
}
