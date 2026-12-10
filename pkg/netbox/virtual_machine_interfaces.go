package netbox

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/network"
	"github.com/funtimecoding/soil/pkg/netbox/refusal"
	"github.com/funtimecoding/soil/pkg/netbox/virtual_machine"
)

func (c *Client) VirtualMachineInterfaces(
	x context.Context,
	m *virtual_machine.Machine,
) ([]*network.Interface, error) {
	result, _, e := c.client.VirtualizationAPI.VirtualizationInterfacesList(
		x,
	).VirtualMachineId([]int32{m.Identifier}).Execute()

	if e != nil {
		return nil, refusal.Classify(e)
	}

	return network.NewVirtualSlice(result.Results), nil
}
