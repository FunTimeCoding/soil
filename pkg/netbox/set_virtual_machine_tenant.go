package netbox

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/generated/client"
	"github.com/funtimecoding/soil/pkg/netbox/virtual_machine"
)

func (c *Client) SetVirtualMachineTenant(
	x context.Context,
	name string,
	tenantName string,
) (*virtual_machine.Machine, error) {
	m, e := c.VirtualMachine(x, name)

	if e != nil {
		return nil, e
	}

	n, f := c.Tenant(x, tenantName)

	if f != nil {
		return nil, f
	}

	q := netbox.NewPatchedWritableVirtualMachineRequest()
	q.SetName(m.Name)
	q.SetTenant(n.Identifier)

	return c.updateVirtualMachine(x, m, q)
}
