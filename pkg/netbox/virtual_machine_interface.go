package netbox

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"github.com/funtimecoding/soil/pkg/netbox/generated/client"
	"github.com/funtimecoding/soil/pkg/netbox/refusal"
	"github.com/funtimecoding/soil/pkg/netbox/virtual_machine"
)

func (c *Client) VirtualMachineInterface(
	x context.Context,
	vm *virtual_machine.Machine,
	name string,
) (*netbox.VMInterface, error) {
	result, _, e := c.client.VirtualizationAPI.VirtualizationInterfacesList(
		x,
	).VirtualMachineId([]int64{vm.Identifier}).Execute()

	if e != nil {
		return nil, refusal.Classify(e)
	}

	for _, i := range result.Results {
		if i.GetName() == name {
			return &i, nil
		}
	}

	return nil, not_found.Format(
		"interface %s not found for VM %s",
		name,
		vm.Name,
	)
}
