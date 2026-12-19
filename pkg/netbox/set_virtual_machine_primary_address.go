package netbox

import (
	"context"
	"fmt"
	"github.com/funtimecoding/soil/pkg/netbox/generated/client"
	"github.com/funtimecoding/soil/pkg/netbox/virtual_machine"
)

func (c *Client) SetVirtualMachinePrimaryAddress(
	x context.Context,
	name string,
	address string,
) (*virtual_machine.Machine, error) {
	target, g := parseAddress(address)

	if g != nil {
		return nil, g
	}

	m, e := c.VirtualMachine(x, name)

	if e != nil {
		return nil, e
	}

	addresses, f := c.VirtualMachineAddresses(x, name)

	if f != nil {
		return nil, f
	}

	match := addresses.Address(target)

	if match == nil {
		return nil, fmt.Errorf(
			"address %s not assigned to virtual machine %s",
			address,
			name,
		)
	}

	q := netbox.NewPatchedWritableVirtualMachineRequest()
	q.SetName(m.Name)
	q.SetPrimaryIp4(match.Identifier)

	return c.updateVirtualMachine(x, m, q)
}
