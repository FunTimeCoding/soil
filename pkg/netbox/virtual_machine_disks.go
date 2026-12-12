package netbox

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/refusal"
	"github.com/funtimecoding/soil/pkg/netbox/virtual_disk"
	"github.com/funtimecoding/soil/pkg/netbox/virtual_machine"
)

func (c *Client) VirtualMachineDisks(
	x context.Context,
	m *virtual_machine.Machine,
) ([]*virtual_disk.Disk, error) {
	result, _, e := c.client.VirtualizationAPI.VirtualizationVirtualDisksList(
		x,
	).VirtualMachineId([]int64{m.Identifier}).Execute()

	if e != nil {
		return nil, refusal.Classify(e)
	}

	return virtual_disk.NewSlice(result.Results), nil
}
