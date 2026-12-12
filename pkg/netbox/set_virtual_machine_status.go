package netbox

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/generated/client"
	"github.com/funtimecoding/soil/pkg/netbox/virtual_machine"
)

func (c *Client) SetVirtualMachineStatus(
	x context.Context,
	name string,
	status string,
) (*virtual_machine.Machine, error) {
	m, e := c.VirtualMachine(x, name)

	if e != nil {
		return nil, e
	}

	q := netbox.NewPatchedWritableVirtualMachineRequest()
	q.SetName(m.Name)
	q.SetStatus(netbox.BulkVirtualMachineRequestStatus(status))

	return c.updateVirtualMachine(x, m, q)
}
