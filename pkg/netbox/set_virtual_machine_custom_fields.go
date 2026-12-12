package netbox

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/generated/client"
	"github.com/funtimecoding/soil/pkg/netbox/virtual_machine"
)

func (c *Client) SetVirtualMachineCustomFields(
	x context.Context,
	name string,
	fields map[string]any,
) (*virtual_machine.Machine, error) {
	m, e := c.VirtualMachine(x, name)

	if e != nil {
		return nil, e
	}

	q := netbox.NewPatchedWritableVirtualMachineRequest()
	q.SetName(m.Name)
	q.SetCustomFields(fields)

	return c.updateVirtualMachine(x, m, q)
}
