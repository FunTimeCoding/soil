package netbox

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/ambiguous"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"github.com/funtimecoding/soil/pkg/netbox/constant"
	"github.com/funtimecoding/soil/pkg/netbox/virtual_machine"
)

func (c *Client) VirtualMachine(
	x context.Context,
	n string,
) (*virtual_machine.Machine, error) {
	result, e := c.VirtualMachines(x)

	if e != nil {
		return nil, e
	}

	var exact []*virtual_machine.Machine

	for _, m := range result {
		if m.Name == n {
			exact = append(exact, m)
		}
	}

	switch len(exact) {
	case 0:
		return nil, not_found.New(constant.VirtualMachineKind, n)
	case 1:
		return exact[0], nil
	}

	return nil, ambiguous.Format(
		constant.HeldTwiceFormat,
		constant.VirtualMachineKind,
		n,
	)
}
