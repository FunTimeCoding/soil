package netbox

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/generated/client"
	"github.com/funtimecoding/soil/pkg/netbox/refusal"
	"github.com/funtimecoding/soil/pkg/netbox/virtual_machine"
)

func (c *Client) CreateVirtualInterface(
	x context.Context,
	vm *virtual_machine.Machine,
	name string,
) (*netbox.VMInterface, error) {
	q := netbox.NewWritableVMInterfaceRequest(name, vm.Identifier)
	result, _, e := c.client.VirtualizationAPI.VirtualizationInterfacesCreate(
		x,
	).WritableVMInterfaceRequest(*q).Execute()

	if e != nil {
		return nil, refusal.Classify(e)
	}

	return result, nil
}
