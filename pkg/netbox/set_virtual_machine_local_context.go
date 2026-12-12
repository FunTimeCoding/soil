package netbox

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/generated/client"
	"github.com/funtimecoding/soil/pkg/netbox/virtual_machine"
)

func (c *Client) SetVirtualMachineLocalContext(
	x context.Context,
	name string,
	payload map[string]any,
) (*virtual_machine.Machine, error) {
	m, e := c.VirtualMachine(x, name)

	if e != nil {
		return nil, e
	}

	q := netbox.NewPatchedWritableVirtualMachineRequest()
	q.SetName(m.Name)
	q.SetLocalContextData(localContext(payload))

	return c.updateVirtualMachine(x, m, q)
}
