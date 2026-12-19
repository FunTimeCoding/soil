package netbox

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/constant"
	"github.com/funtimecoding/soil/pkg/netbox/generated/client"
	"github.com/funtimecoding/soil/pkg/netbox/refusal"
	"github.com/funtimecoding/soil/pkg/netbox/virtual_machine"
	"net"
)

func (c *Client) UpdateVirtualInterface(
	x context.Context,
	vm *virtual_machine.Machine,
	name string,
	h net.HardwareAddr,
) (*netbox.VMInterface, error) {
	p, e := c.EnsurePhysical(x, h)

	if e != nil {
		return nil, e
	}

	i, f := c.VirtualMachineInterface(x, vm, name)

	if f != nil {
		return nil, f
	}

	assigned := p.ObjectType == constant.VirtualInterfaceAddress &&
		p.ObjectIdentifier == i.Identifier

	if !assigned {
		if _, g := c.AssignPhysicalToVirtualInterface(x, p, i.Identifier); g != nil {
			return nil, g
		}
	}

	q := netbox.NewWritableVMInterfaceRequest(name, vm.Identifier)
	q.SetPrimaryMacAddress(p.Identifier)
	result, _, k := c.client.VirtualizationAPI.VirtualizationInterfacesUpdate(
		x,
		i.Identifier,
	).WritableVMInterfaceRequest(*q).Execute()

	if k != nil {
		return nil, refusal.Classify(k)
	}

	return result, nil
}
