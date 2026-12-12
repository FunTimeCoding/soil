package netbox

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/generated/client"
	"github.com/funtimecoding/soil/pkg/netbox/virtual_machine"
)

func (c *Client) SetVirtualMachinePlatform(
	x context.Context,
	name string,
	platformName string,
) (*virtual_machine.Machine, error) {
	m, e := c.VirtualMachine(x, name)

	if e != nil {
		return nil, e
	}

	p, f := c.Platform(x, platformName)

	if f != nil {
		return nil, f
	}

	q := netbox.NewPatchedWritableVirtualMachineRequest()
	q.SetName(m.Name)
	q.SetPlatform(p.Identifier)

	return c.updateVirtualMachine(x, m, q)
}
