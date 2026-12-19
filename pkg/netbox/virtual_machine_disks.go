package netbox

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/generated/client"
	"github.com/funtimecoding/soil/pkg/netbox/refusal"
	"github.com/funtimecoding/soil/pkg/netbox/virtual_disk"
	"github.com/funtimecoding/soil/pkg/netbox/virtual_machine"
)

func (c *Client) VirtualMachineDisks(
	x context.Context,
	m *virtual_machine.Machine,
) ([]*virtual_disk.Disk, error) {
	rows, e := everyPage(
		func(limit int32, offset int32) ([]netbox.VirtualDisk, bool, error) {
			result, _, f := c.client.VirtualizationAPI.VirtualizationVirtualDisksList(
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

	return virtual_disk.NewSlice(rows), nil
}
