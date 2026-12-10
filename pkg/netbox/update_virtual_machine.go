package netbox

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/refusal"
	"github.com/funtimecoding/soil/pkg/netbox/virtual_machine"
	"github.com/netbox-community/go-netbox/v4"
)

func (c *Client) updateVirtualMachine(
	x context.Context,
	m *virtual_machine.Machine,
	q *netbox.PatchedWritableVirtualMachineWithConfigContextRequest,
) (*virtual_machine.Machine, error) {
	result, _, e := c.client.VirtualizationAPI.VirtualizationVirtualMachinesPartialUpdate(
		x,
		m.Identifier,
	).PatchedWritableVirtualMachineWithConfigContextRequest(*q).Execute()

	if e != nil {
		return nil, refusal.Classify(e)
	}

	return virtual_machine.New(result), nil
}
