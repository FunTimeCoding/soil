package netbox

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/generated/client"
	"github.com/funtimecoding/soil/pkg/netbox/refusal"
	"github.com/funtimecoding/soil/pkg/netbox/virtual_machine"
)

func (c *Client) VirtualMachines(x context.Context) ([]*virtual_machine.Machine, error) {
	rows, e := everyPage(
		func(limit int32, offset int32) ([]netbox.VirtualMachine, bool, error) {
			result, _, f := c.client.VirtualizationAPI.VirtualizationVirtualMachinesList(
				x,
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

	return virtual_machine.NewSlice(rows), nil
}
