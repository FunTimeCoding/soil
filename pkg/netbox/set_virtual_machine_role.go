package netbox

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/generated/client"
	"github.com/funtimecoding/soil/pkg/netbox/virtual_machine"
)

func (c *Client) SetVirtualMachineRole(
	x context.Context,
	name string,
	roleName string,
) (*virtual_machine.Machine, error) {
	m, e := c.VirtualMachine(x, name)

	if e != nil {
		return nil, e
	}

	r, f := c.DeviceRole(x, roleName)

	if f != nil {
		return nil, f
	}

	q := netbox.NewPatchedWritableVirtualMachineRequest()
	q.SetName(m.Name)
	q.SetRole(r.Identifier)

	return c.updateVirtualMachine(x, m, q)
}
