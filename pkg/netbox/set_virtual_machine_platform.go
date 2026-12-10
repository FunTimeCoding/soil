package netbox

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/virtual_machine"
	"github.com/netbox-community/go-netbox/v4"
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

	q := netbox.NewPatchedWritableVirtualMachineWithConfigContextRequest()
	q.SetName(m.Name)
	q.SetPlatform(netbox.DeviceTypeRequestDefaultPlatform{Int32: &p.Identifier})

	return c.updateVirtualMachine(x, m, q)
}
