package netbox

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/generated/client"
	"github.com/funtimecoding/soil/pkg/netbox/interface_list"
	"github.com/funtimecoding/soil/pkg/netbox/network"
	"github.com/funtimecoding/soil/pkg/netbox/refusal"
	"github.com/funtimecoding/soil/pkg/netbox/virtual_machine"
)

func (c *Client) VirtualMachineInterfaces(
	x context.Context,
	m *virtual_machine.Machine,
) (interface_list.List, error) {
	rows, e := everyPage(
		func(limit int32, offset int32) ([]netbox.VMInterface, bool, error) {
			result, _, f := c.client.VirtualizationAPI.VirtualizationInterfacesList(
				x,
			).VirtualMachineId(
				[]int64{m.Identifier},
			).
				Limit(limit).
				Offset(offset).
				Execute()

			if f != nil {
				return nil, false, refusal.Classify(f)
			}

			return result.Results, result.Next.Get() != nil, nil
		},
	)

	if e != nil {
		return nil, e
	}

	return network.NewVirtualSlice(rows), nil
}
