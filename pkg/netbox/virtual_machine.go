package netbox

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/constant"
	"github.com/funtimecoding/soil/pkg/netbox/name_match"
	"github.com/funtimecoding/soil/pkg/netbox/refusal"
	"github.com/funtimecoding/soil/pkg/netbox/virtual_machine"
)

func (c *Client) VirtualMachine(
	x context.Context,
	n string,
) (*virtual_machine.Machine, error) {
	listed, _, e := c.client.VirtualizationAPI.VirtualizationVirtualMachinesList(
		x,
	).
		Name([]string{n}).
		Execute()

	if e != nil {
		return nil, refusal.Classify(e)
	}

	return name_match.Exact(
		virtual_machine.NewSlice(listed.Results),
		n,
		func(v *virtual_machine.Machine) string { return v.Name },
		constant.VirtualMachineKind,
	)
}
