package mock_client

import (
	"context"
	netboxConstant "github.com/funtimecoding/soil/pkg/netbox/constant"
	"github.com/funtimecoding/soil/pkg/tool/gonetboxd/generated/client"
)

func (c *Client) UpdateVirtualMachine(
	x context.Context,
	name string,
	body client.UpdateVirtualMachineRequest,
) (client.VirtualMachine, error) {
	if e := x.Err(); e != nil {
		return client.VirtualMachine{}, e
	}

	if c.Failure != nil {
		return client.VirtualMachine{}, c.Failure
	}

	var names []string

	for _, m := range c.VirtualMachineList {
		names = append(names, m.Name)
	}

	if e := heldTwice(names, netboxConstant.VirtualMachineKind, name); e != nil {
		return client.VirtualMachine{}, e
	}

	if c.UpdatedMachines == nil {
		c.UpdatedMachines = map[string]client.UpdateVirtualMachineRequest{}
	}

	c.UpdatedMachines[name] = body

	return client.VirtualMachine{}, nil
}
